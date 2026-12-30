package crud

import (
	"context"
	"encoding/json"
	"net/url"
	"reflect"
	"testing"
	"time"

	"go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/schema"
)

type Item struct {
	ID          int64
	Name        string
	Stock       int
	Active      bool
	AvailableOn *date.Date
}

func createItemsTable(ctx context.Context) error {
	return schema.Create(ctx, "items", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.Integer("stock")
		table.Boolean("active")
		table.Date("available_on").Nullable()
	})
}

func newTestContext(t *testing.T) context.Context {
	t.Helper()

	client := laraveltest.New(t, laravel.Options{
		Drivers: []db.Driver{sqlite.Driver},
		Migrations: []db.Migration{
			{Name: "create_items_table", Run: createItemsTable},
		},
	}, laraveltest.Env(map[string]string{
		"DATABASE_URL": "sqlite::memory:",
	}), laraveltest.RefreshDatabase)
	return client.Context()
}

func createItems(t *testing.T, ctx context.Context, items ...Item) []Item {
	t.Helper()

	for i := range items {
		if err := model.Create(ctx, &items[i]); err != nil {
			t.Fatalf("create item %q: %v", items[i].Name, err)
		}
	}
	return items
}

func TestListReturnsTheRequestedPageInDefinitionOrder(t *testing.T) {
	ctx := newTestContext(t)
	createItems(t, ctx, Item{Name: "Zulu"}, Item{Name: "Alfa"}, Item{Name: "Bravo"})

	definition := Definition[Item]{DefaultOrder: []string{"name", "id"}}
	page, err := List(ctx, definition, ListOptions{Page: pagination.Page{Number: 2, Size: 2}})
	if err != nil {
		t.Fatal(err)
	}

	items := page.Items()
	if len(items) != 1 || items[0].Name != "Zulu" {
		t.Fatalf("page 2 contains %+v; want only Zulu", items)
	}
	if page.CurrentPage() != 2 || page.Total() != 3 {
		t.Errorf("got page %d with %d items in total; want page 2 with 3 items in total", page.CurrentPage(), page.Total())
	}
}

func TestListAppliesTheDefinedFilterOperatorsBeforePagination(t *testing.T) {
	ctx := newTestContext(t)
	createItems(t, ctx,
		Item{Name: "Activo", Stock: 15, Active: true},
		Item{Name: "Debajo del mínimo", Stock: 9},
		Item{Name: "Encima del máximo", Stock: 21},
		Item{Name: "Máximo", Stock: 20},
		Item{Name: "Mínimo", Stock: 10},
	)

	definition := Definition[Item]{
		DefaultOrder: []string{"stock", "id"},
		Filters: []Filter{
			{Key: "min_stock", Column: "stock", Kind: Integer, Operator: GTE},
			{Key: "max_stock", Column: "stock", Kind: Integer, Operator: LTE},
			{Key: "active", Column: "active", Kind: Boolean, Operator: EQ},
		},
	}
	page, err := List(ctx, definition, ListOptions{
		Page:    pagination.Page{Number: 1, Size: 2},
		Filters: url.Values{"min_stock": {"10"}, "max_stock": {"20"}, "active": {"false"}},
	})
	if err != nil {
		t.Fatal(err)
	}

	items := page.Items()
	if len(items) != 2 || items[0].Name != "Mínimo" || items[1].Name != "Máximo" {
		t.Errorf("filtered page contains %+v; want Mínimo and Máximo", items)
	}
	if page.Total() != 2 {
		t.Errorf("filtered total = %d; want 2", page.Total())
	}
}

func TestListMatchesLiteralTextBySubstringOrPrefix(t *testing.T) {
	ctx := newTestContext(t)
	createItems(t, ctx,
		Item{Name: "A_%! al inicio"},
		Item{Name: "Caja A_%! en el medio"},
		Item{Name: "AXYZ! parecido"},
	)

	for _, test := range []struct {
		name     string
		operator FilterOperator
		want     []string
	}{
		{"contains", Contains, []string{"A_%! al inicio", "Caja A_%! en el medio"}},
		{"starts with", StartsWith, []string{"A_%! al inicio"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			definition := Definition[Item]{
				DefaultOrder: []string{"name", "id"},
				Filters:      []Filter{{Key: "search", Column: "name", Kind: Text, Operator: test.operator}},
			}
			page, err := List(ctx, definition, ListOptions{
				Page:    pagination.Page{Size: 10},
				Filters: url.Values{"search": {"A_%!"}},
			})
			if err != nil {
				t.Fatal(err)
			}

			var names []string
			for _, item := range page.Items() {
				names = append(names, item.Name)
			}
			if !reflect.DeepEqual(names, test.want) {
				t.Errorf("matching names = %q; want %q", names, test.want)
			}
		})
	}
}

func TestListMatchesAnyValueOfAMultiSelectFilter(t *testing.T) {
	ctx := newTestContext(t)
	createItems(t, ctx,
		Item{Name: "Diez", Stock: 10},
		Item{Name: "Veinte", Stock: 20},
		Item{Name: "Treinta", Stock: 30},
	)

	definition := Definition[Item]{
		DefaultOrder: []string{"stock", "id"},
		Filters:      []Filter{{Key: "stocks", Column: "stock", Kind: Integer, Operator: In}},
	}
	page, err := List(ctx, definition, ListOptions{
		Page:    pagination.Page{Size: 10},
		Filters: url.Values{"stocks": {"10", "30"}},
	})
	if err != nil {
		t.Fatal(err)
	}

	items := page.Items()
	if len(items) != 2 || items[0].Stock != 10 || items[1].Stock != 30 || page.Total() != 2 {
		t.Errorf("matching items = %+v, total = %d; want only the items with stock 10 and 30", items, page.Total())
	}
}

func TestListIncludesBothDatesInARange(t *testing.T) {
	ctx := newTestContext(t)
	createItems(t, ctx,
		Item{Name: "Antes", AvailableOn: &date.Date{Year: 2026, Month: time.June, Day: 9}},
		Item{Name: "Desde", AvailableOn: &date.Date{Year: 2026, Month: time.June, Day: 10}},
		Item{Name: "Hasta", AvailableOn: &date.Date{Year: 2026, Month: time.June, Day: 20}},
		Item{Name: "Después", AvailableOn: &date.Date{Year: 2026, Month: time.June, Day: 21}},
	)

	definition := Definition[Item]{
		DefaultOrder: []string{"available_on", "id"},
		Filters:      []Filter{{Key: "availability", Column: "available_on", Kind: Date, Operator: Range}},
	}
	page, err := List(ctx, definition, ListOptions{
		Page:    pagination.Page{Size: 10},
		Filters: url.Values{"availability_from": {"2026-06-10"}, "availability_to": {"2026-06-20"}},
	})
	if err != nil {
		t.Fatal(err)
	}

	items := page.Items()
	if len(items) != 2 || items[0].Name != "Desde" || items[1].Name != "Hasta" || page.Total() != 2 {
		t.Errorf("matching items = %+v, total = %d; want only Desde and Hasta", items, page.Total())
	}
}

func TestListRejectsInvalidDateRanges(t *testing.T) {
	ctx := newTestContext(t)
	definition := Definition[Item]{
		Filters: []Filter{{Key: "availability", Column: "available_on", Kind: Date, Operator: Range}},
	}

	for _, test := range []struct {
		name    string
		filters url.Values
	}{
		{"missing end", url.Values{"availability_from": {"2026-06-10"}}},
		{"invalid date", url.Values{"availability_from": {"2026-06-31"}, "availability_to": {"2026-07-01"}}},
		{"reversed bounds", url.Values{"availability_from": {"2026-06-20"}, "availability_to": {"2026-06-10"}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := List(ctx, definition, ListOptions{Filters: test.filters}); err == nil {
				t.Fatal("expected an invalid date range to return an error")
			}
		})
	}
}

func TestDefinitionSchemaDescribesTheDateRange(t *testing.T) {
	definition := Definition[Item]{
		Filters: []Filter{
			{Key: "availability", Column: "available_on", Label: "Disponibilidad", Kind: Date, Operator: Range},
		},
	}

	data, err := json.Marshal(definition.Schema())
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Filters []map[string]string `json:"filters"`
	}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}

	want := []map[string]string{
		{"key": "availability", "label": "Disponibilidad", "kind": "date", "operator": "range"},
	}
	if !reflect.DeepEqual(got.Filters, want) {
		t.Errorf("schema filters = %+v; want %+v", got.Filters, want)
	}
}

func TestDefinitionTakesOnlyDeclaredFilterValuesFromTheQuery(t *testing.T) {
	definition := Definition[Item]{
		Filters: []Filter{
			{Key: "search", Column: "name", Kind: Text, Operator: StartsWith},
			{Key: "active", Column: "active", Kind: Boolean, Operator: EQ},
			{Key: "stocks", Column: "stock", Kind: Integer, Operator: In},
			{Key: "availability", Column: "available_on", Kind: Date, Operator: Range},
		},
	}
	query := url.Values{
		"search":            {"Cua"},
		"active":            {"false"},
		"stocks":            {"10", "30"},
		"availability_from": {"2026-06-10"},
		"availability_to":   {"2026-06-20"},
		"available_on":      {"2026-01-01"},
		"page":              {"2"},
	}

	want := url.Values{
		"search":            {"Cua"},
		"active":            {"false"},
		"stocks":            {"10", "30"},
		"availability_from": {"2026-06-10"},
		"availability_to":   {"2026-06-20"},
	}
	if got := definition.FilterValues(query); !reflect.DeepEqual(got, want) {
		t.Errorf("filter values = %v; want %v", got, want)
	}
}

func TestDefinitionSchemaExposesOnlyTheDisplayConfiguration(t *testing.T) {
	type CatalogItem struct {
		Name   string
		Active bool
	}

	definition := Definition[CatalogItem]{
		Title: "Artículos",
		Columns: []Column{
			{Key: "name", Label: "Nombre"},
			{Key: "active", Label: "Estado", Format: "boolean"},
		},
		DefaultOrder: []string{"name", "id"},
	}

	data, err := json.Marshal(definition.Schema())
	if err != nil {
		t.Fatal(err)
	}

	var got map[string]any
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}

	want := map[string]any{
		"title": "Artículos",
		"columns": []any{
			map[string]any{"key": "name", "label": "Nombre"},
			map[string]any{"key": "active", "label": "Estado", "format": "boolean"},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("schema JSON = %s; want %+v", data, want)
	}
}

type itemInput struct {
	Name  string
	Stock int
}

var itemMutation = MutationDefinition[Item, itemInput]{
	Apply: func(item *Item, input itemInput) {
		item.Name = input.Name
		item.Stock = input.Stock
	},
}

func TestMutationDefinitionPublishesTheFormFields(t *testing.T) {
	definition := MutationDefinition[Item, itemInput]{
		Fields: []FormField{
			{Name: "name", Label: "Nombre", Type: TextInput, Required: true},
			{Name: "active", Label: "Activo", Type: CheckboxInput},
		},
		Apply: itemMutation.Apply,
	}

	data, err := json.Marshal(definition.FormSchema())
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}

	want := map[string]any{
		"fields": []any{
			map[string]any{"name": "name", "label": "Nombre", "type": "text", "required": true},
			map[string]any{"name": "active", "label": "Activo", "type": "checkbox"},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("form schema JSON = %s; want %+v", data, want)
	}
}

func TestCreatePersistsAnItemFromTypedInput(t *testing.T) {
	ctx := newTestContext(t)

	created, err := Create(ctx, itemMutation, itemInput{Name: "Cuaderno", Stock: 10})
	if err != nil {
		t.Fatal(err)
	}
	if created.ID == 0 {
		t.Fatal("created item has no ID")
	}

	stored, err := model.Find[Item](ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Name != "Cuaderno" || stored.Stock != 10 {
		t.Errorf("stored item = %+v; want Cuaderno with stock 10", stored)
	}
}

func TestUpdateChangesTheExistingItem(t *testing.T) {
	ctx := newTestContext(t)
	item := createItems(t, ctx, Item{Name: "Cuaderno", Stock: 10, Active: true})[0]
	id := item.ID

	if err := Update(ctx, itemMutation, &item, itemInput{Name: "Cuaderno A4", Stock: 20}); err != nil {
		t.Fatal(err)
	}

	stored, err := model.Find[Item](ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Name != "Cuaderno A4" || stored.Stock != 20 || !stored.Active {
		t.Errorf("stored item = %+v; want Cuaderno A4, stock 20 and active", stored)
	}
	count, err := model.Query[Item]().Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Errorf("item count = %d; want 1 after updating", count)
	}
}

func TestDeleteRemovesOnlyTheSelectedItem(t *testing.T) {
	ctx := newTestContext(t)
	items := createItems(t, ctx, Item{Name: "Cuaderno"}, Item{Name: "Lápiz"})

	if err := Delete(ctx, &items[0]); err != nil {
		t.Fatal(err)
	}

	if _, err := model.Find[Item](ctx, items[0].ID); !db.IsNotFound(err) {
		t.Errorf("find deleted item: got %v; want not found", err)
	}
	if _, err := model.Find[Item](ctx, items[1].ID); err != nil {
		t.Fatalf("find the other item: %v", err)
	}
}
