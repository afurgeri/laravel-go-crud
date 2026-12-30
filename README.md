# CRUD para Laravel for Go

Definí qué muestra un listado y cómo se guardan los cambios en Go. Los componentes de React usan esas definiciones para mostrar columnas, filtros y formularios. El ejemplo recorre alta, listado, edición y borrado de productos con Laravel for Go 0.7 e Inertia 3.

## 1. Instalá los componentes

Desde la raíz de tu aplicación Laravel for Go, agregá el módulo:

```sh
go get github.com/afurgeri/laravel-go-crud@v0.1.0
```

En `bootstrap/app.go`, importá `github.com/afurgeri/laravel-go-crud` y agregá `crud.Package{}` a `laravel.Options.Packages`:

```go
Packages: []laravel.Package{crud.Package{}},
```

Desde la raíz de la aplicación:

```sh
laravel crud:install
# Equivalente si no tenés el CLI de Laravel:
go run . crud:install
```

El comando copia `ResourceIndex.tsx`, `ResourceForm.tsx`, `ResourceFilters.tsx` y `crud-filters.ts` a `resources/js/components/crud/`. Si lo volvés a ejecutar, copia solo los archivos que falten. Para actualizar una copia modificada, comparala con la fuente de la nueva versión e incorporá los cambios que necesites.

El frontend usa React, Inertia y Tailwind CSS. En los ejemplos de TypeScript, `@/` apunta a `resources/js/`; también podés usar imports relativos. La aplicación aporta su propio layout.

## 2. Configurá el recurso en Go

El ejemplo parte de un modelo Laravel `models.Product` con `ID` (`int64`), `Name` (`string`) y `Active` (`bool`), serializados como `id`, `name` y `active`. La tabla `products` debe existir y el ejemplo supone un índice único sobre `name`.

En `handlers/products/definition.go`, creá un `crud.Definition[T]` para el listado y un `crud.MutationDefinition[T, Input]` para el formulario y el mapeo de campos:

```go
package products

import (
	"app/models"
	"github.com/afurgeri/laravel-go-crud"
)

var productListing = crud.Definition[models.Product]{
	Title: "Productos",
	Columns: []crud.Column{
		{Key: "name", Label: "Nombre"},
		{Key: "active", Label: "Estado", Format: "boolean"},
	},
	Filters: []crud.Filter{
		{Key: "name", Label: "Nombre (contiene)", Column: "name", Kind: crud.Text, Operator: crud.Contains},
	},
	DefaultOrder: []string{"name", "id"},
}

var productMutation = crud.MutationDefinition[models.Product, productForm]{
	Fields: []crud.FormField{
		{Name: "name", Label: "Nombre", Type: crud.TextInput, Required: true},
		{Name: "active", Label: "Activo", Type: crud.CheckboxInput},
	},
	Apply: func(product *models.Product, form productForm) {
		product.Name = form.Name
		product.Active = form.Active
	},
}
```

- `Column.Key` coincide con la clave JSON del registro. `Format` es una indicación que interpreta la página React.
- `Filter.Key` es el parámetro público de la URL; `Filter.Column` es la columna de la base que se consulta. El ejemplo acepta `/products?name=cafe`. `Schema()` envía a React la configuración visible sin exponer el nombre de la columna de la base.
- `DefaultOrder` usa columnas de la base en orden ascendente. Terminá con una columna única, como `id`, para que la paginación tenga un orden estable.
- `FormField.Name` coincide con la clave JSON de `productForm`. `Required` configura el campo de texto en el navegador; las reglas del servidor se declaran en `productForm.Rules()`. `Apply` asigna explícitamente los campos editables.

El formulario de filtros incluido muestra filtros de texto de un solo valor y rangos de fecha. Por ejemplo, un filtro con `Key: "availability"`, `Kind: crud.Date` y `Operator: crud.Range` recibe `availability_from=2026-06-01&availability_to=2026-06-30`; si se usa el rango, ambos extremos son obligatorios. Otros filtros que admite Go, como `crud.Integer`, `crud.Boolean` o `crud.In`, requieren sus propios controles en React para enviar los parámetros.

## 3. Conectá los handlers y las rutas

En `handlers/products/products.go`, el listado conserva los filtros en los enlaces de paginación con `Appends`. Las acciones de escritura validan y resuelven el modelo antes de llamar al CRUD, según corresponda:

```go
package products

import (
	"app/models"
	"github.com/afurgeri/laravel-go-crud"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type productForm struct {
	Name   string `json:"name"`
	Active bool   `json:"active"`
}

func (f *productForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required))
}

func Index(r *web.Request) *web.Response {
	filters := productListing.FilterValues(r.URL.Query())
	products, err := crud.List(r, productListing, crud.ListOptions{
		Page:    r.Page(10),
		Filters: filters,
	})
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Products/Index", inertia.Props{
		"products":     products.Appends(filters),
		"schema":       productListing.Schema(),
		"filterValues": filters,
	})
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Products/Create", inertia.Props{
		"formSchema":    productMutation.FormSchema(),
		"initialValues": productForm{Active: true},
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[productForm]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := crud.Create(r, productMutation, form); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("name", "Ya existe un producto con ese nombre.")
		}
		return web.Fail(err)
	}
	return web.RedirectRoute("products")
}

func Edit(r *web.Request) *web.Response {
	product, err := model.FromRoute[models.Product](r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Products/Edit", inertia.Props{
		"product":    product,
		"formSchema": productMutation.FormSchema(),
	})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[productForm]()
	if err != nil {
		return web.Fail(err)
	}
	product, err := model.FromRoute[models.Product](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := crud.Update(r, productMutation, &product, form); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("name", "Ya existe un producto con ese nombre.")
		}
		return web.Fail(err)
	}
	return web.RedirectRoute("products")
}

func Destroy(r *web.Request) *web.Response {
	product, err := model.FromRoute[models.Product](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := crud.Delete(r, &product); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("products")
}
```

En `routes/web.go`, dentro de `Web`, usá el grupo web de la aplicación con el middleware de Inertia configurado:

```go
route.Get("/products", products.Index).Name("products").Middleware(auth.Authenticate{})
route.Get("/products/create", products.Create).Middleware(auth.Authenticate{})
route.Post("/products", products.Store).Middleware(auth.Authenticate{})
route.Get("/products/{product}/edit", products.Edit).Middleware(auth.Authenticate{})
route.Patch("/products/{product}", products.Update).Middleware(auth.Authenticate{})
route.Delete("/products/{product}", products.Destroy).Middleware(auth.Authenticate{})
```

`model.FromRoute[models.Product]` resuelve el parámetro `{product}`. `ResourceIndex` construye los enlaces de alta y edición y la acción de borrado a partir de `basePath` y del `id` de la fila; usa `name` en las etiquetas de las acciones. Si el recurso requiere permisos específicos, aplicalos en las rutas o en los handlers de la aplicación.

## 4. Creá las páginas Inertia

`resources/js/pages/Products/Index.tsx` recibe la página de resultados, el esquema y los filtros activos. La página decide cómo traducir cada `Format` a contenido de React:

```tsx
import ResourceIndex from '@/components/crud/ResourceIndex';
import type { ResourcePagination } from '@/components/crud/ResourceIndex';
import type { FilterSchema, FilterValues } from '@/components/crud/crud-filters';

type Product = { id: number; name: string; active: boolean };

type ProductsIndexProps = {
    products: ResourcePagination & { data: Product[] };
    schema: {
        title: string;
        columns: { key: keyof Product; label: string; format?: string }[];
        filters?: FilterSchema[];
    };
    filterValues: FilterValues;
};

export default function Index({ products, schema, filterValues }: ProductsIndexProps) {
    return (
        <ResourceIndex
            basePath="/products"
            title={schema.title}
            createLabel="Nuevo producto"
            emptyMessage="Todavía no hay productos."
            columns={schema.columns.map((column) => ({
                label: column.label,
                render: (product: Product) => {
                    const value = product[column.key];
                    if (column.format === 'boolean' && typeof value === 'boolean') {
                        return value ? 'Activo' : 'Inactivo';
                    }
                    return value;
                },
            }))}
            rows={products.data}
            pagination={products}
            filters={schema.filters}
            filterValues={filterValues}
        />
    );
}
```

`resources/js/pages/Products/Create.tsx` usa los valores iniciales enviados por `Create` y hace `POST`:

```tsx
import ResourceForm from '@/components/crud/ResourceForm';
import type { FormSchema } from '@/components/crud/ResourceForm';

type CreateProductProps = {
    formSchema: FormSchema;
    initialValues: { name: string; active: boolean };
};

export default function Create({ formSchema, initialValues }: CreateProductProps) {
    return (
        <ResourceForm
            action="/products"
            method="post"
            cancelHref="/products"
            fields={formSchema.fields}
            initialValues={initialValues}
            submitLabel="Guardar producto"
        />
    );
}
```

`resources/js/pages/Products/Edit.tsx` usa el producto encontrado por `Edit` y hace `PATCH`. La `key` hace que React reinicie el formulario al cambiar de registro:

```tsx
import ResourceForm from '@/components/crud/ResourceForm';
import type { FormSchema } from '@/components/crud/ResourceForm';

type EditProductProps = {
    product: { id: number; name: string; active: boolean };
    formSchema: FormSchema;
};

export default function Edit({ product, formSchema }: EditProductProps) {
    return (
        <ResourceForm
            key={product.id}
            action={`/products/${product.id}`}
            method="patch"
            cancelHref="/products"
            fields={formSchema.fields}
            initialValues={product}
            submitLabel="Guardar cambios"
        />
    );
}
```

Envolvé cada página en el layout de tu aplicación si necesita navegación o estilos compartidos. Para probar el flujo, abrí `/products` con una sesión iniciada, creá un producto, buscalo por nombre, cambiale el estado y borralo desde el listado.

## Organización del paquete

Los archivos Go comparten un solo paquete: `definition.go`, `list.go` y `filter.go` cubren el listado; `form.go` y `mutation.go`, los formularios y la escritura. `package.go` registra el instalador de `install.go`. [`frontend/`](frontend/) contiene las fuentes que se distribuyen con el paquete, mientras que `resources/js/components/crud/` es el destino editable de cada aplicación.

Para modificar lo que se distribuye, editá primero `frontend/` y actualizá también las copias del proyecto de ejemplo. Los modelos, las rutas, las reglas propias de cada recurso y las páginas Inertia pertenecen a la aplicación.
