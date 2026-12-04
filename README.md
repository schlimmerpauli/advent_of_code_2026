# advent_of_code_2026
https://adventofcode.com/

## Project setup

Each day is an independent Go module with its own `go.mod` and executable
`package main`. The root `go.work` lets Go tooling work with all days together.

Days 1, 2, and 4 have empty starters ready for your solutions:

```text
day_N/
├── go.mod
├── main.go
└── files/
    ├── input.txt
    └── task.txt
```

Paste your puzzle input and task into the corresponding files.

Run a day from its directory so relative input paths resolve correctly:

```sh
cd day_1
go run .
go test ./...
```

In VS Code, open the repository root and select the day's debug configuration.

For a new day, create its directory, then run these commands inside it
(replacing `day_N` with the actual directory name):

```sh
go mod init adventofcode/day_N
```

Add a `main.go` with `package main` and `func main()`, then register the module
from the repository root with `go work use ./day_N`. Add a matching VS Code
debug configuration with both `program` and `cwd` pointing to that directory.

The repository root is a workspace, not a module. To check all current days
from the root:

```sh
go test ./day_1/... ./day_2/... ./day_3/... ./day_4/...
```
