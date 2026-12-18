## ADDED Requirements

### Requirement: An unknown path belongs to one directory
A path that names no page SHALL get its error pages, its layouts and its
middleware from one directory: the one the mux prefers for that path, the
literal segment before a parameter at the first segment where two directories
differ, else the deeper directory. The generated handler SHALL choose the
directory for the error page and for the middleware by that one rule, so a
directory beside a parameter directory never gives its middleware to the error
page of another. A package SHALL be below a directory, and guarded by its
middleware, by whole path segments: `administrator` is neither below `admin`
nor guarded by it, and a package outside the route tree is not the tree's.

#### Scenario: A guarded directory beside a parameter directory
- **WHEN** `admin` has middleware, a layout and an error page and holds the directory `{user}`, `{team}/reports` has middleware that refuses no one, and `GET /admin/reports/nothing` names no page
- **THEN** a visitor the middleware of `admin` refuses gets its answer (303), and one it admits gets the error page of `admin` inside the layout of `admin`, behind the middleware of `admin` and no other (`internal/routes/handlertest` `TestGuardBeside`)

#### Scenario: Unknown paths of the directories beside it
- **WHEN** `GET /acme/reports/nothing` and `GET /acme/nothing` name no page in the same tree
- **THEN** the root's error page is rendered, behind the middleware of `{team}/reports` for the first and none for the second (`internal/routes/handlertest` `TestGuardBeside`)

#### Scenario: A name that starts like another
- **WHEN** `admin` has middleware and `administrator` and `admin-x/users` are packages of the tree
- **THEN** none of them is below `admin`, `administrator` has no guard of its own, and a package outside the tree is no package of it (`internal/routes` `TestUnderBySegments`, `TestCodeGuardBySegments`)

### Requirement: The whole name of a route file is checked
The name of a page's or an endpoint's file SHALL be checked whole, also when no
URL segment comes of it (a parameter stands for it, or the name is `index`
followed by something after its last dot). A name outside letters, digits, `-`,
`_`, `.` and `~` SHALL be the error that names get, so a name never reaches the
comments or the Go of the generated links file.

#### Scenario: A name with a line break or a space
- **WHEN** a page file is named `post\nfunc init() { panic(1) }\n//x.go`, `post.go\nvar Injected = 1`, `index.go\nvar Injected = 1` or `a b.go`, or an endpoint file `feed\nvar Injected = 1\n//x.go`
- **THEN** generation fails with `file and directory names in a route tree may use letters, digits, '-', '_', '.' and '~'` (`internal/routes` `TestFileNamesWithoutSegment`)

### Requirement: A directory parameter's type is the expression parsed
The type of `//templstack:param NAME TYPE` SHALL be the expression the
generator parsed, not the words as written: `int/**/` and `int//x` are `int`,
and `string/**/` is `string`. The generated handler SHALL read the value with
the reader of that type, the links SHALL write it as that type, and a page
that takes the parameter with the same type SHALL be accepted.

#### Scenario: A type followed by a comment
- **WHEN** `//templstack:param id int/**/` (or `int//x`) stands above a directory's package clause, or `string/**/`
- **THEN** the handler reads the value with the `int` (or `string`) reader, the link writes it as an `int` (or `string`), and a page `Post(id int)` below is accepted (`internal/routes` `TestDirectoryParameterTypeAsParsed`)

## MODIFIED Requirements

### Requirement: Directories with one URL and different chains
Two directories that give the same URL (a group beside a plain directory, two
directories whose names differ only where names are made one, as `my_admin` and
`my-admin`, or two parameter directories) with different error-page chains or
with different middleware SHALL be an error at generation, naming both. The
generated handler would otherwise answer an unknown path below the URL with the
middleware of the directory whose name sorts first. Different layout chains
SHALL be accepted, since each page has its own layouts.

#### Scenario: Group beside a directory
- **WHEN** group `marketing` and directory `site` both give pages under `/pricing`, with different error pages
- **THEN** generation fails and names both directories

#### Scenario: Different layouts only
- **WHEN** the same two directories have different layouts and the same error pages
- **THEN** generation succeeds and each page is rendered inside its own layouts

#### Scenario: Other middleware
- **WHEN** `my_admin` holds a middleware and a page and `my-admin` holds a page and no middleware, both at the URL `/my-admin`
- **THEN** generation fails with `directory my_admin has the URL /my-admin, as directory my-admin has, but other middleware serves it` (`internal/routes` `TestSharedURLOtherMiddleware`)

#### Scenario: One middleware above both
- **WHEN** the middleware is in the root and the two directories hold none
- **THEN** generation succeeds (`internal/routes` `TestSharedURLOtherMiddleware`)
