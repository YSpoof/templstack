package collisionnames

// Every exported name of rx, which the template imports with a dot, is
// declared here, as each kind of declaration: each gets the report at its
// declaration. TestCollisionNames keeps the list equal to rx's.

type (
	AlignCenter    struct{}
	AlignEnd       struct{}
	Append         struct{}
	Attr           struct{}
	Attrs          struct{}
	Bind           struct{}
	BindAt         struct{}
	BindField      struct{}
	BindGroup      struct{}
	BindOption     struct{}
	Class          struct{}
	Computed       struct{}
	ConfirmLeave   struct{}
	Debounce       struct{}
	StoredHandle   struct{}
	QueryHandle    struct{}
	SnapshotHandle struct{}
)

func Broadcast()         {}
func Derived()           {}
func DetailOf()          {}
func Dispatch()          {}
func Effect()            {}
func ElementByID()       {}
func ElementRef()        {}
func Event()             {}
func Format()            {}
func If()                {}
func Join()              {}
func Leader()            {}
func LiveState()         {}
func LocalStorage()      {}
func NewBroadcastState() {}
func NewLocalState()     {}
func NewMemoryState()    {}
func NewQueryFlagState() {}
func NewQueryState()     {}
func NewSessionState()   {}
func NewSnapshotState()  {}
func OptionValue()       {}
func ScrollOption()      {}

var (
	Keep, Lazy, ParseDecimal, ParseInt int
	ParsedInt, Query, QueryFlag, Ref   int
	SessionStorage, Smooth, Memory     int
	AlignNearest, AlignStart           int
)

const (
	Signal, Snapshot, State, Style = 1, 2, 3, 4
	Text, With, Without            = 5, 6, 7
)
