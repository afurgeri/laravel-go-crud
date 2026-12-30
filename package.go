// Package crud provides reusable CRUD operations and Inertia components.
package crud

import laravel "go.laravel.com"

// Package registers the CRUD installer with Laravel.
type Package struct{}

// Register adds the crud:install command.
func (Package) Register(app *laravel.Registrar) error {
	app.Commands(&installCommand{})
	return nil
}
