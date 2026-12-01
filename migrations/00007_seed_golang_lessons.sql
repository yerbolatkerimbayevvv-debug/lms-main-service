-- +goose Up
-- +goose StatementBegin
INSERT INTO lessons (name, description, content, "order", chapter_id)
VALUES ('What Is Go and Why Use It',
        'A short history of the language and the problems it was designed to solve.',
        $html$<p>Go (often called Golang because of the golang.org domain) is an open source programming language created at Google by Robert Griesemer, Rob Pike and Ken Thompson. The design started in 2007, the language was published in November 2009 and the first stable release, Go 1.0, came out in March 2012.</p>
<p>The authors wanted a language that compiles as fast as a scripting language starts, but produces a native binary and catches type errors at compile time. At that time large C++ projects at Google could take a long time to build, and the code was hard to read for new people in a team.</p>
<h3>Main features</h3>
<ul>
  <li>Static typing with type inference, so the code stays short but safe.</li>
  <li>Fast compilation into a single executable file without external dependencies.</li>
  <li>Garbage collector, so memory does not have to be freed by hand.</li>
  <li>Goroutines and channels as a simple model for concurrent programs.</li>
  <li>A small language specification and a rich standard library (HTTP server, JSON, testing and more).</li>
</ul>
<p>Today Go is widely used for backend services, command line tools and infrastructure software. Docker, Kubernetes and Prometheus are written in Go, which makes the language a common choice for cloud and microservice projects.</p>$html$,
        1,
        (SELECT ch.id
         FROM chapters ch
                  JOIN courses c ON c.id = ch.course_id
         WHERE c.name = 'Golang Developer'
           AND ch.name = 'Introduction to Go'));
-- +goose StatementEnd

-- +goose StatementBegin
INSERT INTO lessons (name, description, content, "order", chapter_id)
VALUES ('Installing Go and Setting Up the Workspace',
        'How to install the Go toolchain and create the first module.',
        $html$<p>The official distribution is available on the download page of the Go website for Windows, macOS and Linux. On Windows and macOS it is an installer, on Linux it is an archive that is usually unpacked into /usr/local/go.</p>
<p>After the installation open a new terminal and check that the go command is available:</p>
<pre><code>go version</code></pre>
<p>The command prints the installed version, for example go1.22.0. If the terminal says that the command is not found, the bin directory of Go is not in the PATH variable.</p>
<h3>Modules</h3>
<p>Go code is organised in modules. A module is a directory with a go.mod file that stores the module path and the list of dependencies. A new module is created with go mod init:</p>
<pre><code>mkdir hello
cd hello
go mod init example.com/hello</code></pre>
<p>Dependencies are added with go get and are downloaded into the module cache, so there is no need to keep them inside the project. The command go mod tidy removes unused dependencies and adds the missing ones.</p>$html$,
        2,
        (SELECT ch.id
         FROM chapters ch
                  JOIN courses c ON c.id = ch.course_id
         WHERE c.name = 'Golang Developer'
           AND ch.name = 'Introduction to Go'));
-- +goose StatementEnd

-- +goose StatementBegin
INSERT INTO lessons (name, description, content, "order", chapter_id)
VALUES ('Your First Go Program',
        'Structure of a Go source file and the commands go run and go build.',
        $html$<p>Create a file main.go inside of the module and put the following code there:</p>
<pre><code>package main

import "fmt"

func main() {
    fmt.Println("Hello, World!")
}</code></pre>
<p>Every Go file starts with a package declaration. The package main is special: it tells the compiler that the result should be an executable program and not a library. The import block lists the packages used in the file, here it is fmt from the standard library, which is responsible for formatted input and output.</p>
<p>The function main is the entry point. When the program starts, main is called, and when main returns, the program exits.</p>
<h3>Running the program</h3>
<pre><code>go run main.go</code></pre>
<p>The command go run compiles the code into a temporary file and starts it right away, which is convenient during development. To get a binary that can be copied to a server use go build:</p>
<pre><code>go build -o hello
./hello</code></pre>
<p>Note that an unused import or an unused local variable is a compile error in Go. It looks strict in the beginning, but keeps the code clean.</p>$html$,
        3,
        (SELECT ch.id
         FROM chapters ch
                  JOIN courses c ON c.id = ch.course_id
         WHERE c.name = 'Golang Developer'
           AND ch.name = 'Introduction to Go'));
-- +goose StatementEnd

-- +goose StatementBegin
INSERT INTO lessons (name, description, content, "order", chapter_id)
VALUES ('Declaring Variables',
        'The var keyword, short declaration with := and zero values.',
        $html$<p>A variable is a named place in memory that stores a value of a specific type. In Go a variable can be declared in several ways.</p>
<h3>The var keyword</h3>
<pre><code>var name string = "Alice"
var age int
var height = 1.75</code></pre>
<p>In the first line the type and the value are given explicitly. In the second line there is no value, so the variable gets a zero value. In the third line the type is inferred from the value on the right side and becomes float64.</p>
<h3>Short declaration</h3>
<p>Inside of functions the operator := declares and initialises a variable in one step:</p>
<pre><code>city := "Almaty"
count, ok := 10, true</code></pre>
<p>The short form cannot be used at package level, and at least one variable on the left side must be new.</p>
<h3>Zero values</h3>
<p>Go has no uninitialised variables. If a value is not provided, the variable holds the zero value of its type: 0 for numbers, an empty string for string, false for bool and nil for pointers, slices, maps, channels, functions and interfaces.</p>$html$,
        1,
        (SELECT ch.id
         FROM chapters ch
                  JOIN courses c ON c.id = ch.course_id
         WHERE c.name = 'Golang Developer'
           AND ch.name = 'Variables and Data Types'));
-- +goose StatementEnd

-- +goose StatementBegin
INSERT INTO lessons (name, description, content, "order", chapter_id)
VALUES ('Basic Data Types',
        'Integers, floating point numbers, strings, booleans and conversions between them.',
        $html$<p>Go is a statically typed language: the type of every variable is known at compile time and cannot change. The basic types can be split into several groups.</p>
<ul>
  <li>Integers: int, int8, int16, int32, int64 and the unsigned versions uint, uint8, uint16, uint32, uint64. The size of int and uint depends on the platform and is 64 bits on modern systems.</li>
  <li>Floating point numbers: float32 and float64. Literals such as 3.14 have the type float64 by default.</li>
  <li>Booleans: bool with the values true and false.</li>
  <li>Strings: string, an immutable sequence of bytes that usually holds UTF-8 text.</li>
  <li>Aliases: byte is the same as uint8 and rune is the same as int32 and represents a Unicode code point.</li>
</ul>
<h3>Type conversion</h3>
<p>Go never converts numeric types implicitly. Even int and int64 are different types, so the conversion has to be written in the code:</p>
<pre><code>var a int = 10
var b float64 = float64(a) / 3
var c int64 = int64(a)</code></pre>
<p>To convert between numbers and strings use the strconv package. strconv.Itoa turns an int into a string and strconv.Atoi parses a string and returns the number together with an error:</p>
<pre><code>n, err := strconv.Atoi("42")
if err != nil {
    fmt.Println("not a number")
}
fmt.Println(n + 1)</code></pre>$html$,
        2,
        (SELECT ch.id
         FROM chapters ch
                  JOIN courses c ON c.id = ch.course_id
         WHERE c.name = 'Golang Developer'
           AND ch.name = 'Variables and Data Types'));
-- +goose StatementEnd

-- +goose StatementBegin
INSERT INTO lessons (name, description, content, "order", chapter_id)
VALUES ('Constants and iota',
        'Declaring constants and building enumerations with iota.',
        $html$<p>A constant is a value that is known at compile time and cannot be changed while the program is running. Constants are declared with the const keyword and can be numbers, strings, booleans or runes.</p>
<pre><code>const Pi = 3.14159
const AppName = "lms-main-service"</code></pre>
<p>Several constants can be grouped in one block. Inside of such a block Go provides the identifier iota. It starts from 0 and grows by one on every line, which makes it a simple way to describe enumerations:</p>
<pre><code>type Weekday int

const (
    Monday Weekday = iota // 0
    Tuesday               // 1
    Wednesday             // 2
)</code></pre>
<p>The expression with iota is repeated for the next lines automatically, so it is enough to write it once. It can be used in expressions as well, for example to define sizes:</p>
<pre><code>const (
    KB = 1 &lt;&lt; (10 * (iota + 1)) // 1024
    MB                          // 1048576
)</code></pre>
<p>Unlike variables, an unused constant does not cause a compile error.</p>$html$,
        3,
        (SELECT ch.id
         FROM chapters ch
                  JOIN courses c ON c.id = ch.course_id
         WHERE c.name = 'Golang Developer'
           AND ch.name = 'Variables and Data Types'));
-- +goose StatementEnd

-- +goose StatementBegin
INSERT INTO lessons (name, description, content, "order", chapter_id)
VALUES ('If-else Statement in Golang',
        'Branching a program with if, else if and else, and the if statement with initialisation.',
        $html$<p>The if statement executes a block of code only when a condition is true. The condition must be an expression of type bool. Unlike C or Java, Go does not require parentheses around the condition, but the curly braces are always mandatory, even for a single line.</p>
<pre><code>age := 20

if age &gt;= 18 {
    fmt.Println("adult")
}</code></pre>
<h3>else and else if</h3>
<p>The else branch runs when the condition is false. Several conditions can be checked one after another with else if. They are evaluated from top to bottom and only the first matching branch is executed:</p>
<pre><code>score := 75

if score &gt;= 90 {
    fmt.Println("excellent")
} else if score &gt;= 70 {
    fmt.Println("good")
} else {
    fmt.Println("try again")
}</code></pre>
<p>The else keyword must be on the same line as the closing brace of the previous block, otherwise the code does not compile.</p>
<h3>If with a short statement</h3>
<p>An if statement can start with a short statement that is executed before the condition. A variable declared there is visible only inside of the if and its else branches. This form is used all the time for error handling:</p>
<pre><code>if n, err := strconv.Atoi(input); err != nil {
    fmt.Println("invalid number:", err)
} else {
    fmt.Println("number is", n)
}</code></pre>
<p>Go has no ternary operator (condition ? a : b), so a regular if-else is used instead.</p>$html$,
        1,
        (SELECT ch.id
         FROM chapters ch
                  JOIN courses c ON c.id = ch.course_id
         WHERE c.name = 'Golang Developer'
           AND ch.name = 'Control Structures'));
-- +goose StatementEnd

-- +goose StatementBegin
INSERT INTO lessons (name, description, content, "order", chapter_id)
VALUES ('Switch Statement in Golang',
        'A cleaner replacement for long if-else chains.',
        $html$<p>The switch statement compares a value with several cases and runs the first one that matches. It is easier to read than a long chain of else if.</p>
<pre><code>day := "sat"

switch day {
case "sat", "sun":
    fmt.Println("weekend")
case "mon":
    fmt.Println("start of the week")
default:
    fmt.Println("working day")
}</code></pre>
<p>There are a few differences from other languages. A case can list several values separated by commas. There is no need to write break: after a matching case is executed, the switch ends. If the next case really has to be executed as well, the fallthrough keyword is used.</p>
<h3>Switch without a value</h3>
<p>When the switch has no expression, every case is a boolean condition. This form is a convenient way to write ranges:</p>
<pre><code>switch {
case temperature &lt; 0:
    fmt.Println("freezing")
case temperature &lt; 20:
    fmt.Println("cool")
default:
    fmt.Println("warm")
}</code></pre>
<p>The default branch is optional and runs when no case matches. It can be placed anywhere in the switch, but usually it is written last.</p>$html$,
        2,
        (SELECT ch.id
         FROM chapters ch
                  JOIN courses c ON c.id = ch.course_id
         WHERE c.name = 'Golang Developer'
           AND ch.name = 'Control Structures'));
-- +goose StatementEnd

-- +goose StatementBegin
INSERT INTO lessons (name, description, content, "order", chapter_id)
VALUES ('For Loop in Golang',
        'The only loop keyword in Go and its different forms.',
        $html$<p>Go has only one loop keyword: for. There is no while or do-while, but for can be written in several forms and covers all of these cases.</p>
<h3>Classic form</h3>
<pre><code>for i := 0; i &lt; 5; i++ {
    fmt.Println(i)
}</code></pre>
<p>The loop has three parts separated by semicolons: the init statement, the condition that is checked before every iteration and the post statement that runs after it.</p>
<h3>For as while</h3>
<p>If only the condition is left, the loop works like while in other languages. A loop without a condition is infinite and is stopped with break or return:</p>
<pre><code>n := 1
for n &lt; 100 {
    n *= 2
}

for {
    // runs until break
    break
}</code></pre>
<h3>Range</h3>
<p>The range form iterates over slices, arrays, strings, maps and channels. For a slice it returns the index and a copy of the element:</p>
<pre><code>languages := []string{"Go", "Python", "Java"}

for i, lang := range languages {
    fmt.Println(i, lang)
}</code></pre>
<p>If the index is not needed it is replaced with the blank identifier _. The keywords break and continue work as usual: break leaves the loop and continue jumps to the next iteration.</p>$html$,
        3,
        (SELECT ch.id
         FROM chapters ch
                  JOIN courses c ON c.id = ch.course_id
         WHERE c.name = 'Golang Developer'
           AND ch.name = 'Control Structures'));
-- +goose StatementEnd

-- +goose StatementBegin
INSERT INTO lessons (name, description, content, "order", chapter_id)
VALUES ('Defining and Calling Functions',
        'Function syntax, parameters, return values and passing arguments by value.',
        $html$<p>A function is a named block of code that takes parameters and may return a result. Functions are declared with the func keyword. The types are written after the names, and the return type goes after the list of parameters.</p>
<pre><code>func add(a int, b int) int {
    return a + b
}

func main() {
    sum := add(2, 3)
    fmt.Println(sum) // 5
}</code></pre>
<p>When several parameters in a row have the same type, the type can be written once: func add(a, b int) int.</p>
<h3>Arguments are passed by value</h3>
<p>Go always passes a copy of the argument. If a function changes its parameter, the original variable stays the same. To change the original, a pointer is passed:</p>
<pre><code>func increment(n *int) {
    *n++
}

func main() {
    counter := 1
    increment(&amp;counter)
    fmt.Println(counter) // 2
}</code></pre>
<h3>Functions are values</h3>
<p>A function can be stored in a variable, passed to another function or returned from it. Functions without a name are called anonymous functions:</p>
<pre><code>square := func(x int) int {
    return x * x
}
fmt.Println(square(4)) // 16</code></pre>
<p>Names that start with a capital letter are exported and visible from other packages, names in lower case are private to the package.</p>$html$,
        1,
        (SELECT ch.id
         FROM chapters ch
                  JOIN courses c ON c.id = ch.course_id
         WHERE c.name = 'Golang Developer'
           AND ch.name = 'Functions'));
-- +goose StatementEnd

-- +goose StatementBegin
INSERT INTO lessons (name, description, content, "order", chapter_id)
VALUES ('Multiple Return Values and Error Handling',
        'Returning a result together with an error and checking it in the calling code.',
        $html$<p>A function in Go can return more than one value. The return types are listed in parentheses:</p>
<pre><code>func divide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, errors.New("division by zero")
    }
    return a / b, nil
}</code></pre>
<p>This feature is the base of error handling. Go has no exceptions for ordinary failures. Instead a function returns an additional value of the built-in type error. If everything is fine the error is nil.</p>
<pre><code>result, err := divide(10, 0)
if err != nil {
    fmt.Println("error:", err)
    return
}
fmt.Println(result)</code></pre>
<p>The caller has to check the error right after the call. It makes the code a bit longer, but every place where something can go wrong is visible.</p>
<h3>Wrapping errors</h3>
<p>When an error is passed up, it is useful to add context to it. The verb %w of fmt.Errorf wraps the original error, and later it can be found with errors.Is or errors.As:</p>
<pre><code>if err != nil {
    return fmt.Errorf("read config: %w", err)
}</code></pre>
<p>A value that is not needed can be skipped with the blank identifier, for example value, _ := strconv.Atoi(s), but ignoring errors is a bad habit.</p>$html$,
        2,
        (SELECT ch.id
         FROM chapters ch
                  JOIN courses c ON c.id = ch.course_id
         WHERE c.name = 'Golang Developer'
           AND ch.name = 'Functions'));
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM lessons
WHERE chapter_id IN (SELECT ch.id
                     FROM chapters ch
                              JOIN courses c ON c.id = ch.course_id
                     WHERE c.name = 'Golang Developer');
-- +goose StatementEnd
