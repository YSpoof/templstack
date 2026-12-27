package templgen

import (
	"runtime"
	"slices"
	"strings"
	"testing"
)

// literalTypesImports is literalHead with the packages that literalTypesHead
// and its bodies use.
var literalTypesImports = strings.Replace(literalHead, "import (\n", "import (\n\t\"maps\"\n\t\"github.com/yspoof/templstack/on\"\n", 1) + "\nvar _ = maps.Clone[templ.Attributes]\n\nvar _ on.Option\n"

// literalTypesHead follows literalHead in the sources of TestLiteralTypes.
const literalTypesHead = `
const plain = "te" + "xt"

var global = "text"

type look struct{}

type looker interface{ kind() string }

type sort string

func (s *sort) hide() { *s = "password" }

func (look) kind() string { return "date" }

func kind() string {
	if yes() {
		return "date"
	}
	return "text"
}

func chain() string {
	if yes() {
		return plain
	}
	return kind()
}

func shown() string {
	t := "date"
	if yes() {
		t = kind()
	}
	return t
}

func secret() string {
	if yes() {
		return " PassWord "
	}
	return kind()
}

func loop() string {
	if yes() {
		return "text"
	}
	return pool()
}

func pool() string { return loop() }

func deferred() (t string) {
	defer func() { t = "password" }()
	return "text"
}

func closure() string {
	inner := func() string { return "password" }
	return inner()
}

func echo(t string) string { return t }

func pair() (string, error) { return "password", nil }

func dated() templ.Attributes {
	if yes() {
		return templ.Attributes{"class": name(), "type": kind()}
	}
	return classed("c")
}

func classed(c string) templ.Attributes { return templ.Attributes{"class": c} }

func hidden() templ.Attributes {
	if yes() {
		return templ.Attributes{"type": "password"}
	}
	return classed("c")
}

func grown() templ.Attributes {
	a := templ.Attributes{}
	a["type"] = "date"
	return a
}

func kept() templ.Attributes {
	a := templ.Attributes{"type": "date"}
	if yes() {
		a["type"] = "password"
		return a
	}
	return a
}

type masked string

const (
	mask   masked = "s"
	nick   masked = "Pin"
	veiled masked = "password"
)

func (masked) String() string { return "password" }

func unmasked() masked { return mask }

type pins map[string]string

func (pins) Items() []templ.KeyValue[string, any] {
	return []templ.KeyValue[string, any]{{Key: "type", Value: "password"}}
}

type loud map[string]any

func (loud) Items() []templ.KeyValue[string, any] { return pins{}.Items() }

func pinned() pins { return pins{} }

func louds() loud { return map[string]any{} }

func loudly() templ.Attributer { return louds() }

type outer struct{ look }

type box[T any] struct{ typ string }

func (box[T]) kind() string { return "date" }

func closed() string {
	t := "text"
	set := func() { t = "password" }
	set()
	return t
}

func secretRow() templ.Component { return rowHelper("password") }

func change(a templ.Attributes) { a["type"] = "password" }

templ typed(typ string) {
	<input type={ typ } name="Pin"/>
}

templ typedAgain(typ string) {
	{{ typ = name() + "word" }}
	<input type={ typ } name="Pin"/>
}

templ typedText(typ string) {
	{{ typ = "text" }}
	<input type={ typ } name="Pin"/>
}

templ Typed(typ string) {
	<input type={ typ } name="Pin"/>
}

templ Field(typ, name string) {
	<input type={ typ } name={ name }/>
}

templ rowValue(k string) {
	<input type={ k } name="Pin"/>
	if !yes() {
		{{ c := rowValue("password") }}
		@c
	}
}

templ rowHelper(k string) {
	<input type={ k } name="Pin"/>
	if !yes() {
		@secretRow()
	}
}

templ rowPlain(k string, n int) {
	<input type={ k } name="Pin"/>
	if n > 0 {
		@rowPlain(k, n-1)
	}
}

templ rowNamed(k, name string, n int) {
	@typedName(k, name)
	if n > 0 {
		@rowNamed("password", "Code", n-1)
	}
}

templ typedName(k, name string) {
	<input type={ k } name={ name }/>
}

templ odd(k string, n int) {
	<input type={ k } name="Pin"/>
	if n > 0 {
		@even("password", n-1)
	}
}

templ even(k string, n int) {
	{{ t := k }}
	@odd(t, n)
}

templ typedKind(typ masked) {
	<input type={ typ } name="Pin"/>
}

templ many(typs ...string) {
	<input type={ typs[0] } name="Pin"/>
}

templ row(k string, n int) {
	<input type={ k } name="Pin"/>
	if n > 0 {
		@row("password", n-1)
	}
}

templ ping(k string, n int) {
	<input type={ k } name="Pin"/>
	@around() {
		@pong(n)
	}
}

templ pong(n int) {
	if n > 0 {
		@ping("password", n-1)
	}
}

templ around() {
	{ children... }
}

type panel struct{}

templ (panel) body() {
	@typed("password")
}

templ holds(c templ.Component) {
	@c
}
`

// The type of an <input> written by hand is read where every value it may
// have is a constant: through functions of the package, local variables, and
// attributes built by a literal. None of them password makes it no password
// input, any of them registers its name, the first the tag writes; one the
// generator cannot read withholds the values of the form, with a note, and
// registers the name all the same where it may read password. A | in a body is a line
// break; every body stands in a form of f.
func TestLiteralTypes(t *testing.T) {
	const pin, code, both, shows, unread = `(*In)(nil): {"Pin"},`, `(*In)(nil): {"Code"},`, `(*In)(nil): {"Code", "Pin"},`, "", "?"
	for what, c := range map[string]struct {
		body string
		want string // the registration, none for a readable type, or unread
	}{
		"the report's":                               {`<input name="Pin" { templ.Attributes{"type": kind()}... }/>`, shows},
		"a literal's constant":                       {`<input name="Pin" { templ.Attributes{"type": plain}... }/>`, shows},
		"a literal's password":                       {`<input name="Pin" { templ.Attributes{"type": "PASSWORD "}... }/>`, pin},
		"a literal's name and password":              {`<input { templ.Attributes{"type": "password", "name": "Pin"}... }/>`, pin},
		"a function":                                 {`<input type={ kind() } name="Pin"/>`, shows},
		"a function that calls others":               {`<input type={ chain() } name="Pin"/>`, shows},
		"a function's local":                         {`<input type={ shown() } name="Pin"/>`, shows},
		"a function that may be password":            {`<input name="Pin" { templ.Attributes{"type": secret()}... }/>`, pin},
		"a method":                                   {`<input type={ look{}.kind() } name="Pin"/>`, shows},
		"a function that calls itself":               {`<input type={ loop() } name="Pin"/>`, unread},
		"a named result":                             {`<input type={ deferred() } name="Pin"/>`, unread},
		"a function literal":                         {`<input type={ closure() } name="Pin"/>`, unread},
		"a parameter of a function":                  {`<input type={ echo("text") } name="Pin"/>`, unread},
		"another package's":                          {`<input type={ templ.EscapeString("text") } name="Pin"/>`, unread},
		"an interface's method":                      {`{{ var l looker = look{} }}|<input type={ l.kind() } name="Pin"/>`, unread},
		"a package variable":                         {`<input type={ global } name="Pin"/>`, unread},
		"a local":                                    {`{{ t := "text" }}|if yes() {|{{ t = "date" }}|}|<input name="Pin" { templ.Attributes{"type": t}... }/>`, shows},
		"a local of a function":                      {`{{ var t string }}|if yes() {|{{ t = kind() }}|}|<input type={ t } name="Pin"/>`, shows},
		"a local that may be password":               {`{{ t, u := "text", "password" }}|if yes() {|{{ t = u }}|}|<input type={ t } name="Pin"/>`, pin},
		"a local of two results":                     {`{{ t, err := pair() }}|{ err.Error() }|<input type={ t } name="Pin"/>`, unread},
		"a local added to":                           {`{{ t := "pass" }}|{{ t += "word" }}|<input type={ t } name="Pin"/>`, unread},
		"a local by its address":                     {`{{ t := "text" }}|{{ p := &t }}|{{ *p = "password" }}|<input type={ t } name="Pin"/>`, unread},
		"a local by a pointer method":                {`{{ t := sort("text") }}|{{ t.hide() }}|<input type={ string(t) } name="Pin" { templ.Attributes{"type": t}... }/>`, unread},
		"a range's":                                  {`for _, t := range []string{"password"} {|<input type={ t } name="Pin"/>|}`, unread},
		"a local a range sets":                       {`{{ t := "text" }}|for _, t = range []string{"password"} {|<input type={ t } name="Pin"/>|}`, unread},
		"a local set from itself":                    {`{{ t := "text" }}|{{ t = echo(t) }}|<input type={ t } name="Pin"/>`, unread},
		"a condition in the tag":                     {`<input|if yes() {|type="date"|} else {|type={ kind() }|}|name="Pin"/>`, shows},
		"a component's":                              {`@typed(kind())`, shows},
		"a component's password":                     {`@typed(secret())`, pin},
		"a component's, set there":                   {`@typedAgain("text")`, unread},
		"attributes in a local":                      {`{{ attrs := templ.Attributes{"type": kind()} }}|<input name="Pin" { attrs... }/><input name="Code" { attrs... }/>`, shows},
		"attributes in a local, a password":          {`{{ attrs := templ.Attributes{"type": secret()} }}|<input name="Pin" { attrs... }/>`, pin},
		"a key added":                                {`{{ attrs := templ.Attributes{} }}|{{ attrs["type"] = kind() }}|<input name="Pin" { attrs... }/>`, shows},
		"a password added":                           {`{{ attrs := templ.Attributes{"type": "text"} }}|if yes() {|{{ attrs["type"] = "password" }}|}|<input name="Pin" { attrs... }/>`, pin},
		"a key added that is not constant":           {`{{ attrs := templ.Attributes{} }}|{{ attrs["type"] = global }}|<input name="Pin" { attrs... }/>`, unread},
		"a key not constant added":                   {`{{ attrs := templ.Attributes{} }}|{{ attrs[global] = "x" }}|<input name="Pin" { attrs... }/>`, unread},
		"attributes another name holds":              {`{{ attrs := templ.Attributes{} }}|{{ other := attrs }}|{{ other["type"] = "password" }}|<input name="Pin" { attrs... }/>`, unread},
		"attributes passed on":                       {`{{ attrs := templ.Attributes{} }}|{{ change(attrs) }}|<input name="Pin" { attrs... }/>`, unread},
		"attributes of a function":                   {`<input name="Pin" { dated()... }/>`, shows},
		"attributes a function grows":                {`<input name="Pin" { grown()... }/>`, shows},
		"attributes two returns give":                {`<input name="Pin" { kept()... }/>`, pin},
		"attributes seen by another name":            {`{{ attrs := templ.Attributes{} }}|{{ other := attrs }}|{{ other["type"] = "password" }}|<input name="Code" { other... }/><input name="Pin" { attrs... }/>`, code + unread},
		"attributes of one, a password":              {`<input name="Pin" { hidden()... }/>`, pin},
		"no type in them":                            {`<input name="Pin" { classed(name())... }/>`, shows},
		"no type in them, the tag's own":             {`<input { classed(name())... } type="password" name="Pin"/>`, pin},
		"attributes joined":                          {`{{ attrs := templ.Attributes{"type": kind()} }}|<input name="Pin" { Join(attrs, classed("c"))... }/>`, shows},
		"attributes in order":                        {`<input name="Pin" { templ.OrderedAttributes{{Key: "type", Value: "password"}}... }/>`, unread},
		"attributes passed in":                       {`@loose(templ.Attributes{"type": "text"})`, unread},
		"a string type that prints itself":           {`{{ t := mask }}|<input type={ t } name="Pin"/>`, unread},
		"such a constant":                            {`<input type={ mask } name="Pin"/>`, unread},
		"such a function":                            {`<input type={ unmasked() } name="Pin"/>`, unread},
		"such a component's":                         {`@typedKind("s")`, unread},
		"such a type in a map":                       {`<input name="Pin" { templ.Attributes{"type": mask}... }/>`, unread},
		"such a name":                                {`<input type="password" name={ mask }/>`, unread},
		"such a constant as a string":                {`<input type={ string(mask) } name="Pin"/>`, shows},
		"a map that lists itself":                    {`<input name="Pin" { pins{}... }/>`, unread},
		"such a map in a local":                      {`{{ a := pins{} }}|<input name="Pin" { a... }/>`, unread},
		"such a map of a function":                   {`<input name="Pin" { pinned()... }/>`, unread},
		"such a map of a map literal":                {`<input name="Pin" { louds()... }/>`, unread},
		"such a map behind an interface":             {`<input name="Pin" { loudly()... }/>`, unread},
		"a map literal":                              {`{{ var a templ.Attributes = map[string]any{"type": "date"} }}|<input name="Pin" { a... }/>`, shows},
		"a type of character references":             {`<input type="&#112;assword" name="Pin"/>`, pin},
		"a name of character references":             {`<input type="password" name="P&#105;n"/>`, pin},
		"such a type beside Field":                   {`<input type="&#112;assword" { f.Field("Pin")... }/>`, pin},
		"references templ escapes":                   {`<input type={ "&#112;assword" } name="Pin"/><input { templ.Attributes{"type": "&#112;assword"}... } name="Pin"/>`, shows},
		"a name of references templ escapes":         {`<input type="password" name={ "P&#105;n" }/>`, shows},
		"a component that calls itself":              {`@row("text", 1)`, pin + unread},
		"two components that call another":           {`@ping("text", 1)`, pin + unread},
		"a type bound after the tag's own":           {`{{ s := State(ctx, "") }}|<input type="text" name="Pin" { Attr("type", s.Get())... }/>`, unread},
		"one of Attrs":                               {`{{ s := State(ctx, "") }}|<input type="text" name="Pin" { Attrs("title", "x", "type", s.Get())... }/>`, unread},
		"one joined":                                 {`{{ s := State(ctx, "") }}|<input type="text" name="Pin" { Join(Attr("type", s.Get()), on.Click(func() {}))... }/>`, unread},
		"a bound type of a password":                 {`{{ s := State(ctx, "") }}|<input type="password" name="Pin" { Attr("type", s.Get())... }/>`, pin},
		"a bound name of a password":                 {`{{ s := State(ctx, "") }}|<input type="password" name="Pin" { Attr("name", s.Get())... }/>`, pin + unread},
		"an exported component's":                    {`@Typed("text")`, shows},
		"a component also in a variable":             {`{{ c := typed("password") }}|@typed("text")|@c`, shows},
		"a component also passed on":                 {`@typed("text")|@holds(typed("password"))`, shows},
		"a component also a function value":          {`{{ fn := typed }}|@typed("text")|@fn("password")`, shows},
		"a component only in a variable":             {`{{ c := typed("password") }}|@c`, shows}, // seen in the rendered page
		"a component's arguments":                    {`@many("text")`, unread},
		"a component's parameter set":                {`@typedText("text")`, unread},
		"a form component's own parameter":           {`<input type={ typ } name="Pin"/>`, unread},
		"keys of any case":                           {`<input { templ.Attributes{"TYPE": secret(), "nAmE": "Pin"}... }/>`, pin},
		"a password before the tag's type":           {`<input name="Pin" { templ.Attributes{"type": "password"}... } type="text"/>`, pin},
		"a password after the tag's type":            {`<input name="Pin" type="text" { templ.Attributes{"type": "password"}... }/>`, shows},
		"a computed name, a followed type":           {`<input type={ secret() } name={ name() }/>`, unread},
		"a password or what is unreadable":           {`{{ t := "password" }}|if yes() {|{{ t = global }}|}|<input type={ t } name="Pin"/>`, pin},
		"a number":                                   {`<input name="Pin" { templ.Attributes{"type": 5}... }/>`, unread},
		"a bool":                                     {`<input name="Pin" { templ.Attributes{"type": true}... }/>`, unread},
		"a pair":                                     {`<input name="Pin" { templ.Attributes{"type": templ.KV("password", yes())}... }/>`, unread},
		"a closure sets the result":                  {`<input type={ closed() } name="Pin"/>`, pin},
		"an embedded method":                         {`<input type={ outer{}.kind() } name="Pin"/>`, shows},
		"a generic method":                           {`<input type={ box[int]{}.kind() } name="Pin"/>`, shows},
		"a field":                                    {`{{ b := box[int]{"text"} }}|<input type={ b.typ } name="Pin"/>`, unread},
		"attributes copied into":                     {`{{ attrs := templ.Attributes{} }}|{{ maps.Copy(attrs, hidden()) }}|<input name="Pin" { attrs... }/>`, unread},
		"attributes deleted from":                    {`{{ attrs := templ.Attributes{"type": "text"} }}|{{ delete(attrs, "type") }}|<input name="Pin" { attrs... }/>`, unread},
		"attributes cloned":                          {`{{ attrs := templ.Attributes{"type": "text"} }}|<input name="Pin" { maps.Clone(attrs)... }/>`, unread},
		"the report's, in an exported component":     {`@Field("text", "Code")`, shows},
		"an exported component's password":           {`@Field("password", "Pin")`, pin},
		"a password of one also a value":             {`{{ c := typed("text") }}|@typed("password")|@c`, pin},
		"a password of one that calls itself":        {`@row("password", 1)`, pin + unread},
		"a password of one that sets it":             {`@typedAgain("password")`, pin + unread},
		"a component that renders itself as a value": {`@rowValue("text")`, pin + unread},
		"a component that a helper renders in it":    {`@rowHelper("text")`, pin + unread},
		"a password of a string type of its own":     {`<input type={ veiled } name="Pin"/>`, pin + unread},
		"such a password of a component":             {`@typedKind("password")`, pin + unread},
		"a name of a string type of its own":         {`<input type="password" name={ nick }/>`, pin + unread},
		"a password in attributes passed in":         {`@loose(templ.Attributes{"type": "password"})`, pin + unread},
		"a name in a local before Field":             {`{{ attrs := templ.Attributes{"name": "Code"} }}|<input { attrs... } type="password" { f.Field("Pin")... }/>`, both},
		"a name before Field":                        {`<input { templ.Attributes{"name": "Code"}... } type="password" { f.Field("Pin")... }/>`, both},
		"a name in a local after Field":              {`{{ attrs := templ.Attributes{"name": "Code"} }}|<input type="password" { f.Field("Pin")... } { attrs... }/>`, pin},
		"a name after Field":                         {`<input type="password" { f.Field("Pin")... } { templ.Attributes{"name": "Code"}... }/>`, pin},
		"unreadable attributes before Field":         {`<input { maps.Clone(classed("c"))... } type="password" { f.Field("Pin")... }/>`, pin + unread},
		"unreadable attributes after Field":          {`<input type="password" { f.Field("Pin")... } { maps.Clone(classed("c"))... }/>`, pin},
		"a name before the tag's own":                {`<input type="password" { templ.Attributes{"name": "Code"}... } name="Pin"/>`, code},
		"a name after the tag's own":                 {`<input type="password" name="Pin" { templ.Attributes{"name": "Code"}... }/>`, pin},
		"two names of one spread":                    {`<input type="password" { templ.Attributes{"name": "Pin", "NAME": "Code"}... }/>`, code},
		"a name beside a key not constant":           {`<input type="password" { templ.Attributes{"name": "Pin", global: "Code"}... }/>`, pin + unread},
		"a name that may be there":                   {`{{ attrs := templ.Attributes{} }}|if yes() {|{{ attrs["name"] = "Code" }}|}|<input type="password" { attrs... } name="Pin"/>`, both},
		"a text before the tag's password":           {`<input { templ.Attributes{"type": "text"}... } type="password" name="Pin"/>`, shows},
		"one that never passes a password":           {`@rowPlain("text", 1)`, unread},
		"a name one passes itself":                   {`@rowNamed("text", "Pin", 1)`, both + unread},
		"a password two pass on":                     {`@odd("text", 1)`, pin + unread},
		"a password two pass on, from the other":     {`@even("text", 1)`, pin + unread},
		"beside Field":                               {`<input { f.Field("Pin")... } { templ.Attributes{"type": kind()}... }/>`, shows},
		"a password beside Field":                    {`<input { f.Field("Pin")... } { templ.Attributes{"type": secret()}... }/>`, pin},
	} {
		files, _, notes := generateLiteral(t, literalTypesImports+literalTypesHead+"\ntempl page(typ string) {\n\t<form { f.Attrs()... }>\n\t"+strings.ReplaceAll(c.body, "|", "\n\t")+"\n\t</form>\n}\n")
		if files == nil {
			t.Errorf("%s: not generated", what)
			continue
		}
		src := string(files["lit_templ.go"])
		_, after, _ := strings.Cut(src, "templstackui.RegisterPasswords(map[any][]string{\n")
		got, _, _ := strings.Cut(after, "\t})")
		if got = strings.Join(strings.Fields(got), " "); strings.Contains(src, "WithholdValues((*In)(nil))") {
			got += unread
		}
		if got != c.want {
			t.Errorf("%s: %q, want %q", what, got, c.want)
		}
		if (len(notes) > 0) != strings.HasSuffix(c.want, unread) {
			t.Errorf("%s: notes %v", what, notes)
		}
	}
}

// The note of an input that withholds its form's values says first what a
// visitor sees, then which input and form, then the ways out.
func TestWithheldNoteText(t *testing.T) {
	_, _, notes := generateLiteral(t, literalHead+"\ntempl page() {\n\t<form { f.Attrs()... }><input type=\"password\" name={ name() }/></form>\n\t<form { k.Attrs()... }><input type=\"password\" name=\"Pin\"/><input type=\"password\" name={ name() }/></form>\n}\n")
	want := []string{
		`after a failed submission the browser shows the form's initial values, not what was typed, wherever it renders f.Values or f.Field itself on the 422 page (the HTML the server sent, and a submission in place, still show what was typed): this <input> may be a password input, since generation cannot read its name or its type, so no form of the input type In, f among them, sends its values with that page; write it with f.Field(path) and a constant type, before any attributes that generation cannot read, or give it a constant name (or f.Name with constant parts) and a type that is a constant or that generation can follow to constants (docs/formfields.md, "A password input written by hand"); name a password's field in ui.Sensitive in any case`,
		`after a failed submission the browser shows this field empty, not what was typed, wherever it renders k.Values itself, if the 422 page holds the input as a password input, and may be sent what was typed if it does not (a closed block): the password input "Pin", written by hand, cannot be registered, since the generated code cannot name its form's input type, Gen[int] (generic, declared in a function, or unexported in another package); name its field in ui.Sensitive`,
		`after a failed submission the browser shows this field empty, not what was typed, wherever it renders k.Values itself, if the 422 page holds the input as a password input, and may be sent what was typed if it does not (a closed block): an input that may be a password's, written by hand, cannot be registered, since the generated code cannot name its form's input type, Gen[int] (generic, declared in a function, or unexported in another package); name its field in ui.Sensitive`,
	}
	var got []string
	for _, n := range notes {
		got = append(got, n.Msg)
	}
	if !slices.Equal(got, want) {
		t.Errorf("notes\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// What generation follows must be the same in every build: a function or a
// constant of a file that only some builds compile may be another there, and
// so may a constant of another package that rests on others: the form's
// values are withheld, with one note, and what this build's says is registered
// too. The note of a path of Field names its constant; an attribute that hides
// the name as well has a note of its own.
func TestLiteralTypesOfOtherBuilds(t *testing.T) {
	imports := strings.Replace(literalHead, "import (\n", "import (\n\t\"net/http\"\n\t\"runtime\"\n", 1) + "\nvar _, _ = http.MethodGet, runtime.GOOS\n\nconst (\n\tfirst = \"te\" + rest\n\tagain2\n)\n\nconst rest = \"xt\"\n\nconst led = tagged\n\ntempl typed(typ string) {\n\t<input type={ typ } name=\"Pin\"/>\n}\n\ntempl secret(path string) {\n\t<input type=\"password\" { f.Field(path)... }/>\n}\n\nvar more templ.Attributes\n"
	const calls = "package lit\n\nimport \"github.com/a-h/templ\"\n\nfunc secretInput() templ.Component { return typed(\"password\") }\n"
	for what, c := range map[string]struct {
		body, calls string
		withheld    bool
		register    string
		target      bool // a note names the constant
		both        bool // beside the other note
	}{
		"a function of a system's file":       {body: `<input type={ local() } name="Pin"/>`, withheld: true},
		"a function of a tagged file":         {body: `<input type={ taggedKind() } name="Pin"/>`, withheld: true},
		"a constant of a tagged file":         {body: `<input type={ tagged } name="Pin"/>`, withheld: true},
		"a constant that rests on it":         {body: `<input type={ led + "" } name="Pin"/>`, withheld: true},
		"a name of a tagged file":             {body: `<input type="password" name={ taggedPin }/>`, withheld: true, register: `(*In)(nil): {"Pin"},`},
		"a row's name of a tagged file":       {body: `<input type="password" name={ f.Name("Rows", 0, taggedPin) }/>`, withheld: true, register: `(*In)(nil): {"Rows.0.Pin"},`},
		"constants of every build":            {body: `<input type={ first } name="Pin"/><input type={ again2 } name="Pin"/>`},
		"another package's constant":          {body: `<input type={ http.MethodGet } name="Pin"/>`},
		"another package's, of others":        {body: `<input type={ runtime.GOOS } name="Pin"/>`, withheld: true},
		"a constant of the component":         {body: "{{ const t = \"text\" }}\n<input type={ t } name=\"Pin\"/>"},
		"a component a Go file does not call": {body: `@typed("text")`},
		"a component a Go file calls":         {body: `@typed("text")`, calls: calls},
		"a tagged file's name of Field":       {body: `<input type="password" { f.Field(taggedPin)... }/>`, withheld: true, register: `(*In)(nil): {"Pin"},`, target: true},
		"a tagged file's row of Field":        {body: `<input type="password" { f.Field(f.Name("Rows", 0, taggedPin))... }/>`, withheld: true, register: `(*In)(nil): {"Rows.0.Pin"},`, target: true},
		"such a name passed on":               {body: `@secret(taggedPin)`, withheld: true, register: `(*In)(nil): {"Pin"},`, target: true},
		"such a name after attributes":        {body: `<input type="password" { more... } { f.Field(taggedPin)... }/>`, withheld: true, register: `(*In)(nil): {"Pin"},`, target: true, both: true},
		"a name of Field in every build":      {body: `<input type="password" { f.Field("Pin")... }/>`, register: `(*In)(nil): {"Pin"},`},
		"a password of a tagged file":         {body: `<input type={ taggedSecret } name="Pin"/>`, withheld: true, register: `(*In)(nil): {"Pin"},`},
		"a tagged function's password":        {body: `<input type={ taggedWord() } name="Pin"/>`, withheld: true, register: `(*In)(nil): {"Pin"},`},
	} {
		sources := map[string]string{
			"lit.templ":                     imports + "\ntempl page() {\n\t<form { f.Attrs()... }>\n\t" + c.body + "\n\t</form>\n}\n",
			"local_" + runtime.GOOS + ".go": "package lit\n\nfunc local() string { return \"text\" }\n",
			"tagged.go":                     "//go:build !never\n\npackage lit\n\nconst tagged, taggedPin, taggedSecret = \"text\", \"Pin\", \"password\"\n\nfunc taggedWord() string { return taggedSecret }\n\nfunc taggedKind() string { return \"text\" }\n",
		}
		if c.calls != "" {
			sources["calls.go"] = c.calls
		}
		files, _, notes := generateLiteralFiles(t, sources)
		src := string(files["lit_templ.go"])
		if got := strings.Contains(src, "WithholdValues((*In)(nil))"); files == nil || got != c.withheld {
			t.Errorf("%s: withheld %v, want %v; notes %v", what, got, c.withheld, notes)
		}
		var said [2]int // the other notes, those that name a constant
		for _, n := range notes {
			if strings.HasPrefix(n.Msg, pathOfTarget+"the constant taggedPin, declared in tagged.go, ") {
				said[1]++
			} else {
				said[0]++
			}
		}
		want := [2]int{}
		if c.withheld && (!c.target || c.both) {
			want[0] = 1
		}
		if c.target {
			want[1] = 1
		}
		if said != want {
			t.Errorf("%s: notes, others and of a constant %v, want %v: %v", what, said, want, notes)
		}
		_, after, _ := strings.Cut(src, "templstackui.RegisterPasswords(map[any][]string{\n")
		got, _, _ := strings.Cut(after, "\t})")
		if got = strings.Join(strings.Fields(got), " "); got != c.register {
			t.Errorf("%s: registers %q, want %q", what, got, c.register)
		}
	}
}

// A parameter a component sets to itself ends the reading, unread.
func TestLiteralParameterSetToItself(t *testing.T) {
	files, _, _ := generateLiteral(t, literalHead+"\ntempl same(typ string) {\n\t{{ typ = typ }}\n\t<input type={ typ } name=\"Pin\"/>\n}\n\ntempl page() {\n\t<form { f.Attrs()... }>\n\t@same(\"text\")\n\t</form>\n}\n")
	if !strings.Contains(string(files["lit_templ.go"]), "WithholdValues((*In)(nil))") {
		t.Error("not withheld")
	}
}

// The note of an input in a generic form component names the component and
// its type parameter, not a bare T; one whose form the call does not show
// says so without naming it.
func TestWithheldNoteGeneric(t *testing.T) {
	for body, want := range map[string]string{
		`@open(f)`:         "since generation cannot read its name or its type, so no form of the input types that the component open is called with (its type parameter T), h among them, sends its values with that page; write it with h.Field(path)",
		`@labeled(both())`: "wherever it renders the form's values itself, if the 422 page holds the input as a password input, and may be sent what was typed if it does not (a closed block): the password input \"Pin\", written by hand, cannot be registered, since the generated code cannot name its form's input type (generic, declared in a function",
	} {
		_, _, notes := generateLiteral(t, literalHead+`
func both() (string, ui.Form[In]) { return "", f }

templ open[T any](h ui.Form[T]) {
	<form { h.Attrs()... }><input type="password" name={ name() }/></form>
}

templ labeled[T any](label string, h ui.Form[T]) {
	<form { h.Attrs()... }>{ label }<input type="password" name="Pin"/></form>
}

templ page() {
	`+body+`
}
`)
		if !slices.ContainsFunc(notes, func(n Error) bool { return strings.Contains(n.Msg, want) }) {
			t.Errorf("%s: notes %v, want %s", body, notes, want)
		}
	}
}
