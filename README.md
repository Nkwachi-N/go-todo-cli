# Todo CLI

I built this to learn Go. And what better way to learn than building the hardest thing I could think of... a todo CLI app. (Yes, I'm being sarcastic. But hey, it covers a lot of ground!)

My tutor? None other than **Claude Code** and the **Go Docs**.

## What It Does

A command-line todo manager that stores your tasks in a local JSON file. Simple, colorful, and functional.

```bash
todo-cli add "Learn Go"
todo-cli list
todo-cli complete 1
todo-cli edit 1 "Master Go"
todo-cli delete 1
```

### Commands

| Command | Description |
|---------|-------------|
| `add "task"` | Add a new todo |
| `list` | Show all todos |
| `list -c` | Show only completed |
| `list -u` | Show only uncompleted |
| `complete <id>` | Mark a todo as done |
| `edit <id> "text"` | Update a todo's description |
| `delete <id>` | Remove a todo |

## How I Built It (The Journey)

This is the exact order I followed. Each phase built on the previous one.

### Phase 1: Project Setup
- [x] Initialize Go module (`go mod init`)
- [x] Set up Cobra root command with `cobra-cli init`
- [x] Verify `todo-cli --help` works

### Phase 2: Data Layer
- [x] Define `Todo` struct with JSON tags
- [x] Implement `Load()` - read todos from JSON file
- [x] Implement `Save()` - write todos to JSON file

### Phase 3: Commands
- [x] Implement `add` command
- [x] Implement `list` command (basic)
- [x] Add `-c` and `-u` flags to list
- [x] Implement `complete` command
- [x] Implement `delete` command

### Phase 4: Polish
- [x] Add colors with `fatih/color`
- [x] Add `edit` command

## Project Structure

```
todo-cli/
├── main.go           # Entry point
├── cmd/
│   ├── root.go       # Root command setup
│   ├── add.go        # Add command
│   ├── list.go       # List command with flags
│   ├── complete.go   # Complete command
│   ├── delete.go     # Delete command
│   └── edit.go       # Edit command
├── todo/
│   ├── todo.go       # Todo struct
│   └── storage.go    # JSON file read/write
├── go.mod
└── README.md
```

## Things I Learned Along The Way

### Methods Live Outside Structs
Coming from OOP, I expected methods inside the struct. Nope. In Go, you define them separately with a receiver:

```go
func (t Todo) GetDescription() string {
    return t.Description
}
```

The `(t Todo)` part links it to the struct. 

### For Loops Do Everything
Go only has `for`. No `while`, no `foreach`. But `for` with `range` is beautiful:

```go
for index, value := range mySlice {
    // index and value available here
}
```

Use `_` to ignore a value you don't need: `for _, value := range mySlice`

### Pointers Matter When Modifying
In a range loop, `value` is a COPY. To modify the original:

```go
for i, t := range todolist {
    todolist[i].Completed = true  // modifies original
    t.Completed = true            // modifies copy (useless)
}
```

### Zero Values, Not Nil
Go doesn't have null for primitives. Everything has a "zero value":
- `bool` → `false`
- `int` → `0`
- `string` → `""`
- Pointers/slices → `nil`

A `bool` can never be `nil`. But `*bool` (pointer to bool) can be.

### Deleting From Slices
There's no built-in delete. Options:
```go
// Using slices package (Go 1.21+)
todolist = slices.Delete(todolist, i, i+1)

// Or filter into new slice
var newList []Todo
for _, t := range todolist {
    if t.ID != idToDelete {
        newList = append(newList, t)
    }
}
```

### Type Conversions Need a Library
I knew string to int needs parsing (it can fail), but I was surprised Go doesn't have this built into the language. You need the `strconv` package:
```go
import "strconv"

id, err := strconv.Atoi("42")  // "Atoi" = ASCII to Integer
```

Coming from other languages where `int("42")` just works, having to import a library felt odd.

### Cobra Flags
`BoolVarP` stores in your variable, `BoolP` returns a pointer you retrieve later:
```go
// Option 1: Store in variable
var showCompleted bool
cmd.Flags().BoolVarP(&showCompleted, "completed", "c", false, "description")

// Option 2: Retrieve later
cmd.Flags().BoolP("completed", "c", false, "description")
val, _ := cmd.Flags().GetBool("completed")
```

## Resources

- [Cobra Documentation](https://cobra.dev/)
- [Go by Example](https://gobyexample.com/)
- [JSON and Go](https://go.dev/blog/json)
- [fatih/color](https://github.com/fatih/color)

---

Built with curiosity and a lot of "how do I do this in Go?" moments.
