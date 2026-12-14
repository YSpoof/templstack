package bindat

type Row struct {
	Key  int
	Note string
	Tags []string
}

type Keyless struct{ Note string }

type Tag struct {
	Key  string
	Name string
}

type ID int

type Named struct {
	Key  ID
	Note string
}

type Label string

type Embedded struct {
	Key int
	Label
}
