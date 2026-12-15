package collisionuses

// Join, QueryFlag and Keep are the application's, and the dot import of rx
// in the template meets them: the errors at their uses there name them and
// follow from the collisions, so they are dropped. Errors that do not name
// them stay: those that name only a type of rx, and the
// undefined name below.
type Join struct{ Sep string }

var defaultJoin = Join{Sep: ", "}

func joined(j Join) string { return j.Sep }

var _ = undefinedName

func QueryFlag() string { return "q" }

var Keep = 1
