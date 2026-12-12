package laravelcoda_test

import (
	"errors"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/bowerbird-si/laravel-go-coda"
	"github.com/bowerbird-si/laravel-go-coda/laravelcoda"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"
	"go.laravel.com/webtest"
)

func ExampleNew() {
	_ = laravel.Options{
		Packages: []laravel.Package{
			laravelcoda.New(laravelcoda.Config{
				Limits: coda.Limits{MaxBytes: 4 << 20, MaxRecords: 25_000},
			}),
		},
	}
}

func inspect(r *web.Request) *web.Response {
	var form struct {
		Statement *web.Upload `json:"statement"`
	}
	if err := r.BindInto(&form); err != nil {
		return web.Fail(err)
	}
	importer := laravelcoda.From(r)
	statements, err := importer.ParseUpload(form.Statement)
	if errors.Is(err, coda.ErrInputTooLarge) {
		return web.JSON(nil).WithStatus(http.StatusRequestEntityTooLarge)
	}
	if err != nil {
		return web.JSON(nil).WithStatus(http.StatusUnprocessableEntity)
	}
	records, err := importer.ParseRawUpload(form.Statement)
	if err != nil {
		return web.JSON(nil).WithStatus(http.StatusUnprocessableEntity)
	}
	header, ok := records[0].(coda.Header)
	if !ok {
		return web.JSON(nil).WithStatus(http.StatusUnprocessableEntity)
	}
	return web.JSON(map[string]any{
		"latin1":     strings.Contains(header.AccountName, "É"),
		"statements": len(statements),
	})
}

func TestUploadUsesConfiguredLimitsAndBothViews(t *testing.T) {
	latin1, err := os.ReadFile("../testdata/cases/coda/latin1-encoding.cod")
	if err != nil {
		t.Fatal(err)
	}
	client := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{laravelcoda.New(laravelcoda.Config{
			Limits: coda.Limits{MaxBytes: uint64(len(latin1)), MaxRecords: 20},
		})},
		Routes: laravel.Routes{
			API: func(route *routing.Router, _ *config.Config) {
				route.Post("/inspect", inspect)
			},
		},
	})
	client.Upload("/api/inspect", nil, webtest.File{
		Field: "statement", Name: "placeholder.cod", Content: latin1,
	}).AssertOK().AssertJSON(map[string]any{"latin1": true, "statements": 1})
	client.Upload("/api/inspect", nil, webtest.File{
		Field: "statement", Name: "large.cod", Content: make([]byte, len(latin1)+1),
	}).AssertStatus(http.StatusRequestEntityTooLarge)
}
