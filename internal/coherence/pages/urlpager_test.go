package pages_test

// The pager whose links templ.URL sanitises (view/urlpager.templ), with
// hostile links, and in a block over the URL state.
func init() { paths = append(paths, "/urlpager", "/urlpager?page=3") }
