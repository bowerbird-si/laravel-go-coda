// Package laravelcoda integrates the CODA parser with Laravel for Go.
package laravelcoda

import (
	"context"
	"errors"
	"os"

	"github.com/bowerbird-si/laravel-go-coda"
	laravel "go.laravel.com"
	"go.laravel.com/web"
)

// Config applies the same byte and record limits to both parser views. PHP applications
// construct the parser directly.
type Config struct {
	Limits coda.Limits
}

// Package installs the CODA service. Its zero value uses coda.DefaultLimits.
type Package struct {
	parser coda.Parser
}

// New returns a Laravel package with configured parser limits.
func New(config Config) Package { return Package{parser: coda.NewParser(config.Limits)} }

// Register makes the parser available to Laravel request handlers.
func (p Package) Register(app *laravel.Registrar) error {
	if app == nil {
		return errors.New("laravelcoda: registrar is nil")
	}
	app.Services(&Importer{parser: p.parser})
	return nil
}

// Importer exposes the PHP simple and raw file parsers to Laravel upload handlers.
type Importer struct {
	parser coda.Parser
}

// From resolves the application's CODA importer. It has Laravel's usual
// service resolution requirements: ctx must belong to an app with Package installed.
func From(ctx context.Context) *Importer { return laravel.ServicesOf[*Importer](ctx) }

// ParseUpload parses a Laravel-owned upload into statements, like PHP Parser::parseFile.
// Call it before the request returns. The framework owns the temporary file.
func (i *Importer) ParseUpload(upload *web.Upload) ([]coda.Statement, error) {
	file, err := i.open(upload)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return i.parser.ParseReader(file)
}

// ParseRawUpload parses a Laravel-owned upload into individual records, like the PHP raw file parser.
func (i *Importer) ParseRawUpload(upload *web.Upload) ([]coda.Record, error) {
	file, err := i.open(upload)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return i.parser.ParseRawReader(file)
}

func (i *Importer) open(upload *web.Upload) (*os.File, error) {
	if upload == nil {
		return nil, coda.ErrIO
	}
	if upload.Size > 0 && uint64(upload.Size) > i.parser.Limits().MaxBytes {
		return nil, coda.ErrInputTooLarge
	}
	file, err := upload.Open()
	if err != nil {
		return nil, coda.ErrIO
	}
	return file, nil
}
