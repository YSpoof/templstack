package main

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

// Item is a row of the order. Key, a hidden field, keys the row: the
// "Remove" button names it, the shard matches rows by it, and every row
// sends it, so each row is one pair at least.
type Item struct {
	Key         int
	Description string
	Quantity    int
	Price       float64
}

// Order is what the form sends: its rows are Items.0.Description and so
// on. Add is the button "Add a row", Remove the button "Remove" of a row,
// whose value is the row's key; 0 is none.
type Order struct {
	Customer string
	Items    []Item
	Add      bool
	Remove   int
}

// Amount is what the totals read of a row: its key, and its quantity and
// price as typed. Typing writes the amounts, never the keys the rows'
// shard takes, so it asks the server for nothing.
type Amount struct {
	Key      int
	Quantity string
	Price    string
}

// maxRows caps the rows of an order.
const maxRows = 50

// maxAmount caps a row's quantity and its price, so the saved total, at
// most 50 rows of maxAmount times maxAmount in cents, stays far inside an
// int: without it a crafted quantity wraps the total to any value.
const maxAmount = 1_000_000

// maxName caps the customer's name and a row's description, in bytes: both
// are kept and shown to every visitor, and the name is the detail of the
// event formrows:saved, which holds at most 256 bytes (a longer one fails
// the call).
const maxName = 80

// maxText caps the text of a quantity or a price in the amounts, the most
// rx.ParseDecimal reads.
const maxText = 64

// overlong reports whether an amount holds a text over maxText: the
// amounts come from the visitor, and a text of any length would be held in
// memory, parsed and sent back in the answer's signal table.
func overlong(amounts []Amount) bool {
	for _, a := range amounts {
		if len(a.Quantity) > maxText || len(a.Price) > maxText {
			return true
		}
	}
	return false
}

// fieldID is the id of a field's control: id, or the field's name for "".
func fieldID(id, name string) string {
	if id == "" {
		return name
	}
	return id
}

// fresh is the order a new form starts with: one empty row.
func fresh() Order { return Order{Items: []Item{{Key: 1}}} }

// keysOf returns the keys of items, in order.
func keysOf(items []Item) []int {
	keys := []int{}
	for _, it := range items {
		keys = append(keys, it.Key)
	}
	return keys
}

// amountsOf returns the amounts of items as the page writes them.
func amountsOf(items []Item) []Amount {
	amounts := make([]Amount, len(items))
	for i, it := range items {
		amounts[i] = Amount{Key: it.Key, Quantity: rx.Format(it.Quantity), Price: rx.Format(it.Price)}
	}
	return amounts
}

// itemAt returns items[i] when it has key, as on a page shown again by
// ui.Again; otherwise an empty row of key, as for a row added in place,
// whose kept neighbors keep what was typed in them.
func itemAt(items []Item, i, key int) Item {
	if i < len(items) && items[i].Key == key {
		return items[i]
	}
	return Item{Key: key}
}

// amountsFor returns an amount per key, in the keys' order: the one amounts
// holds, or an empty one for a row added in place, which the inputs of the
// row are bound to. Rows runs it on the server only.
func amountsFor(keys []int, amounts []Amount) []Amount {
	out := make([]Amount, len(keys))
	for i, k := range keys {
		out[i] = amountOf(amounts, k)
	}
	return out
}

// The functions below run on the server and, translated, in the browser
// (docs/functions.md, "Package functions"). The keys and the amounts
// come from the visitor; Rows refuses more than maxRows of either, so none
// of them walks more.

// nextKey returns a key above every key of keys.
func nextKey(keys []int) int {
	next := 1
	for _, k := range keys {
		if k >= next {
			next = k + 1
		}
	}
	return next
}

// without returns keys without key.
func without(keys []int, key int) []int {
	kept := []int{}
	for _, k := range keys {
		if k != key {
			kept = rx.Append(kept, k)
		}
	}
	return kept
}

// amountOf returns the amount of the row of key, empty when it has none.
func amountOf(amounts []Amount, key int) Amount {
	for _, a := range amounts {
		if a.Key == key {
			return a
		}
	}
	return Amount{Key: key}
}

// lineCents returns the quantity times the price of a row, in cents; a
// quantity or price that does not read counts 0.
func lineCents(a Amount) int {
	return rx.ParseInt(a.Quantity).Value * rx.ParseDecimal(a.Price, 2).Value
}

// money writes cents as "6.00".
func money(c int) string {
	sign := ""
	if c < 0 {
		sign = "-"
		c = -c
	}
	frac := strconv.Itoa(c % 100)
	if c%100 < 10 {
		frac = "0" + frac
	}
	return sign + strconv.Itoa(c/100) + "." + frac
}

// totalText is the total of the rows of keys, in the browser as it is
// typed and on the server when it is saved.
func totalText(keys []int, amounts []Amount) string {
	total := 0
	for _, k := range keys {
		total += lineCents(amountOf(amounts, k))
	}
	return money(total)
}

// saved is the last order saved, a stand-in for a database.
var saved struct {
	sync.Mutex
	order Order
	total string
	ok    bool
}

// lastSaved returns the last order saved and its total.
func lastSaved() (Order, string, bool) {
	saved.Lock()
	defer saved.Unlock()
	return saved.order, saved.total, saved.ok
}

// lastOrder is the shard of the last order saved, rendered again after a
// save in place.
var lastOrder = ui.NewShard0("formrows.lastOrder", LastOrder)

// order adds or removes a row by showing the form again (ui.Again), which
// is what the buttons do without JavaScript; otherwise it checks the order
// and saves it, then stays on the page and says so (formrows:saved).
var order = ui.NewForm("formrows.order", func(cx *ui.Cx, in Order) error {
	switch {
	case in.Add:
		if len(in.Items) >= maxRows {
			return errors.Join(ui.Again(in), ui.Invalid("", "An order holds at most 50 rows."))
		}
		in.Items = append(in.Items, Item{Key: nextKey(keysOf(in.Items))})
		return ui.Again(in)
	case in.Remove > 0:
		in.Items = slices.DeleteFunc(in.Items, func(it Item) bool { return it.Key == in.Remove })
		return ui.Again(in)
	}
	var errs []error
	switch {
	case strings.TrimSpace(in.Customer) == "":
		errs = append(errs, ui.Invalid("Customer", "is required"))
	case len(in.Customer) > maxName:
		errs = append(errs, ui.Invalid("Customer", "is at most 80 characters"))
	}
	if len(in.Items) == 0 {
		errs = append(errs, ui.Invalid("", "Add a row at least."))
	}
	if len(in.Items) > maxRows { // a crafted body: the page adds no row beyond the cap
		errs = append(errs, ui.Invalid("", "An order holds at most 50 rows."))
	}
	for i, it := range in.Items {
		// The names of a row's fields, as order.Name writes them; Name
		// itself cannot be called in order's own declaration.
		row := "Items." + strconv.Itoa(i) + "."
		switch {
		case strings.TrimSpace(it.Description) == "":
			errs = append(errs, ui.Invalid(row+"Description", "is required"))
		case len(it.Description) > maxName:
			errs = append(errs, ui.Invalid(row+"Description", "is at most 80 characters"))
		}
		switch {
		case it.Quantity <= 0:
			errs = append(errs, ui.Invalid(row+"Quantity", "must be positive"))
		case it.Quantity > maxAmount:
			errs = append(errs, ui.Invalid(row+"Quantity", "must be at most 1000000"))
		}
		switch {
		case it.Price < 0:
			errs = append(errs, ui.Invalid(row+"Price", "must not be negative"))
		case it.Price > maxAmount:
			errs = append(errs, ui.Invalid(row+"Price", "must be at most 1000000"))
		case !rx.ParseDecimal(rx.Format(it.Price), 2).OK:
			errs = append(errs, ui.Invalid(row+"Price", "must have at most two decimals"))
		}
	}
	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	saved.Lock()
	saved.order, saved.total, saved.ok = in, totalText(keysOf(in.Items), amountsOf(in.Items)), true
	saved.Unlock()
	cx.Refresh(lastOrder)
	cx.Emit("formrows:saved", in.Customer)
	cx.Stay()
	return nil
})

// orderRows is the shard of the rows, over the signal of the rows' keys
// only: their structure. Its rows disable their buttons while it is
// pending, so it refers to itself: assigned in init (docs/shards.md).
var orderRows ui.Shard1[rx.Signal[[]int]]

func init() { orderRows = ui.NewShard1("formrows.rows", Rows) }

// rowIDs returns the element id of each row: from its key, so that the id
// stays when the rows are renumbered and the update in place keeps what
// was typed; a key a crafted body repeats takes its index too, so no id
// repeats.
func rowIDs(keys []int) []string {
	ids := make([]string, len(keys))
	seen := map[int]bool{}
	for i, k := range keys {
		ids[i] = "item-" + strconv.Itoa(k)
		if seen[k] {
			ids[i] += "x" + strconv.Itoa(i)
		}
		seen[k] = true
	}
	return ids
}
