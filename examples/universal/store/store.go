// Package store holds the products of examples/universal: the resources
// the pages read and the procedures their handlers call, kept in memory.
package store

import (
	"slices"
	"strings"
	"sync"

	"github.com/yspoof/templstack/ui"
)

// Product is a product as the store keeps it.
type Product struct {
	ID    int
	Name  string
	Note  string
	Price int // cents
	Added int // milliseconds since 1970
	Stars int
}

// Draft is what the detail page's editor changes.
type Draft struct {
	Name string
	Note string
}

// Row is what the list shows of a product.
type Row struct {
	ID    int
	Name  string
	Price int // cents
	Added int // milliseconds since 1970
	Stars int
}

// Shown is what the detail page shows of a product.
type Shown struct {
	Name  string
	Note  string
	Price int // cents
	Stars int
}

// Listing is one page of the list, and the shop's name.
type Listing struct {
	Shop               string
	Items              []Row
	Page, Pages, Total int
}

// MaxNote is the longest note of a product, in bytes.
const MaxNote = 200

// PerPage is how many products a page of the list shows.
const PerPage = 3

// MaxProducts bounds the store: anyone who can load the page can call Add,
// so a full store drops its oldest product.
const MaxProducts = 100

// data is the store, newest first; Reset puts it back as the program
// starts.
var data struct {
	sync.Mutex
	products []Product
	next     int
}

func init() { Reset() }

// Reset puts the store back as the program starts: the tests start from it.
func Reset() {
	data.Lock()
	defer data.Unlock()
	data.products = []Product{
		{ID: 7, Name: "Teapot", Note: "Cast iron.", Price: 4590, Added: 1765980000000, Stars: 5},
		{ID: 6, Name: "Kettle", Note: "Whistles.", Price: 2999, Added: 1765800000000, Stars: 4},
		{ID: 5, Name: "Mug", Note: "Holds 350 ml.", Price: 1250, Added: 1765500000000, Stars: 3},
		{ID: 4, Name: "Saucer", Note: "", Price: 650, Added: 1765100000000, Stars: 2},
		{ID: 3, Name: "Spoon", Note: "Silver & <steel>.", Price: 320, Added: 1764800000000, Stars: 4},
		{ID: 2, Name: "Strainer", Note: "Fine mesh.", Price: 899, Added: 1764400000000, Stars: 1},
		{ID: 1, Name: "Tray", Note: "Oak.", Price: 3400, Added: 1764000000000, Stars: 5},
	}
	data.next = 8
}

// shop is the shop's name.
const shop = "The Tea Shop"

// Shop is the shop's name, which no page of the list changes: the list's
// title reads it rather than a page of Products.
var Shop = ui.NewResource0("universal.shop", func(cx *ui.Cx) (string, error) {
	return shop, nil
})

// Products is one page of the list: a page out of range shows the nearest.
var Products = ui.NewResource1("universal.products", func(cx *ui.Cx, page int) (Listing, error) {
	data.Lock()
	defer data.Unlock()
	pages := max((len(data.products)+PerPage-1)/PerPage, 1)
	page = min(max(page, 1), pages)
	start := (page - 1) * PerPage
	var items []Row
	for _, p := range data.products[start:min(start+PerPage, len(data.products))] {
		items = append(items, Row{ID: p.ID, Name: p.Name, Price: p.Price, Added: p.Added, Stars: p.Stars})
	}
	return Listing{Shop: shop, Items: items, Page: page, Pages: pages, Total: len(data.products)}, nil
})

// Detail is one product; an unknown id is a 404.
var Detail = ui.NewResource1("universal.detail", func(cx *ui.Cx, id int) (Shown, error) {
	data.Lock()
	defer data.Unlock()
	if i := slices.IndexFunc(data.products, func(p Product) bool { return p.ID == id }); i >= 0 {
		p := data.products[i]
		return Shown{Name: p.Name, Note: p.Note, Price: p.Price, Stars: p.Stars}, nil
	}
	cx.Fail(404)
	return Shown{}, nil
})

// Add adds a product at the top of the list, dropping the oldest of a full
// store, and refreshes the list, which it declares with ui.Refreshes: the
// call's answer carries the page the browser shows, so it asks nothing more.
// It returns the new product's name, or "" for a name that is empty or
// longer than 40 bytes.
var Add = ui.NewProc1("universal.add", func(cx *ui.Cx, name string) string {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 40 {
		return ""
	}
	data.Lock()
	p := Product{ID: data.next, Name: name, Price: 100 * data.next, Added: 1766000000000, Stars: data.next % 6}
	data.next++
	data.products = slices.Insert(data.products, 0, p)[:min(len(data.products)+1, MaxProducts)]
	data.Unlock()
	cx.Refresh(Products)
	return name
}, ui.Refreshes(Products))

// Save writes the draft of the product id and refreshes it and the list.
// It returns "Saved", or "" for an unknown id, an empty name, or a name or a
// note that is too long: the draft is the visitor's, kept and shown to all.
var Save = ui.NewProc2("universal.save", func(cx *ui.Cx, id int, d Draft) string {
	name := strings.TrimSpace(d.Name)
	if name == "" || len(name) > 40 || len(d.Note) > MaxNote {
		return ""
	}
	data.Lock()
	i := slices.IndexFunc(data.products, func(p Product) bool { return p.ID == id })
	if i >= 0 {
		data.products[i].Name, data.products[i].Note = name, d.Note
	}
	data.Unlock()
	if i < 0 {
		return ""
	}
	cx.Refresh(Detail, Products)
	return "Saved"
}, ui.Refreshes(Detail, Products))
