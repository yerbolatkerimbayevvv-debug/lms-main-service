-- +goose Up
-- +goose StatementBegin
INSERT INTO lessons (name, description, content, "order", chapter_id)
VALUES ('What Is Python',
        'History of the language, its philosophy and typical areas of use.',
        $html$<p>Python is a high-level, interpreted programming language created by Guido van Rossum. The first version was released in 1991. The name does not come from the snake: the author was a fan of the British comedy show Monty Python's Flying Circus.</p>
<p>The main idea of Python is readability. Blocks of code are marked with indentation instead of curly braces, and the syntax is close to plain English. Because of that the language is often recommended as the first one to learn.</p>
<h3>Where Python is used</h3>
<ul>
  <li>Web development with frameworks such as Django, Flask and FastAPI.</li>
  <li>Data analysis and machine learning with NumPy, pandas, scikit-learn and PyTorch.</li>
  <li>Automation and scripting: working with files, reports, system administration.</li>
  <li>Testing and prototyping, because a working program can be written very quickly.</li>
</ul>
<p>Python is dynamically typed: the type belongs to a value and not to a variable, and it is checked while the program is running. The current line of the language is Python 3. Python 2 reached its end of life in 2020 and should not be used for new projects.</p>$html$,
        1,
        (SELECT ch.id
         FROM chapters ch
                  JOIN courses c ON c.id = ch.course_id
         WHERE c.name = 'Python Developer'
           AND ch.name = 'Getting Started with Python'));
-- +goose StatementEnd

-- +goose StatementBegin
INSERT INTO lessons (name, description, content, "order", chapter_id)
VALUES ('Running Your First Python Script',
        'The interactive shell, running a file and the print function.',
        $html$<p>After installing Python from python.org check the version in a terminal. On Windows the command is usually python, on Linux and macOS it is python3:</p>
<pre><code>python --version</code></pre>
<h3>Interactive mode</h3>
<p>If Python is started without arguments, it opens the interactive shell, also called REPL. Every line is executed right after pressing Enter, so it is a good place for small experiments:</p>
<pre><code>&gt;&gt;&gt; 2 + 3
5
&gt;&gt;&gt; print("Hello, World!")
Hello, World!</code></pre>
<p>To leave the shell type exit() or press Ctrl+D (Ctrl+Z and Enter on Windows).</p>
<h3>Running a file</h3>
<p>Real programs are saved in files with the .py extension. Create a file hello.py:</p>
<pre><code>name = input("What is your name? ")
print(f"Hello, {name}!")</code></pre>
<p>And run it with the interpreter:</p>
<pre><code>python hello.py</code></pre>
<p>The function input reads a line from the keyboard and always returns a string. The function print writes its arguments to the screen. The letter f before the quotes makes an f-string, where expressions in curly braces are replaced with their values.</p>$html$,
        2,
        (SELECT ch.id
         FROM chapters ch
                  JOIN courses c ON c.id = ch.course_id
         WHERE c.name = 'Python Developer'
           AND ch.name = 'Getting Started with Python'));
-- +goose StatementEnd

-- +goose StatementBegin
INSERT INTO lessons (name, description, content, "order", chapter_id)
VALUES ('Numbers and Strings',
        'Integer and floating point numbers, arithmetic operators and basic work with text.',
        $html$<p>Python has two main numeric types: int for whole numbers and float for numbers with a fractional part. An int has no fixed size and can be as large as the memory allows.</p>
<pre><code>a = 7
b = 2

print(a + b)   # 9
print(a / b)   # 3.5
print(a // b)  # 3
print(a % b)   # 1
print(a ** b)  # 49</code></pre>
<p>The operator / always returns a float. For integer division use //, the operator % gives the remainder and ** raises a number to a power.</p>
<h3>Strings</h3>
<p>A string is a sequence of characters in single or double quotes. Strings are immutable: every operation creates a new string and does not change the old one.</p>
<pre><code>course = "Python Developer"

print(len(course))        # 16
print(course.upper())     # PYTHON DEVELOPER
print(course[0])          # P
print(course[0:6])        # Python
print("Dev" in course)    # True</code></pre>
<p>Characters are numbered from zero. A slice [start:end] returns a part of the string, where the end index is not included. A number is converted to a string with str(), and a string to a number with int() or float().</p>$html$,
        1,
        (SELECT ch.id
         FROM chapters ch
                  JOIN courses c ON c.id = ch.course_id
         WHERE c.name = 'Python Developer'
           AND ch.name = 'Python Data Types'));
-- +goose StatementEnd

-- +goose StatementBegin
INSERT INTO lessons (name, description, content, "order", chapter_id)
VALUES ('Lists and Dictionaries',
        'The two collections that are used in almost every Python program.',
        $html$<p>A list is an ordered collection of elements that can be changed. It is written in square brackets, and the elements may have different types.</p>
<pre><code>languages = ["Go", "Python", "Java"]

languages.append("Kotlin")
print(languages[1])     # Python
print(languages[-1])    # Kotlin
print(len(languages))   # 4

languages.remove("Java")</code></pre>
<p>A negative index counts from the end of the list. The method append adds an element to the end, remove deletes the first element with the given value and sort orders the list in place.</p>
<h3>Dictionaries</h3>
<p>A dictionary stores pairs of a key and a value. It is written in curly braces. The keys must be unique and immutable, most often they are strings or numbers.</p>
<pre><code>student = {"name": "Aliya", "age": 21}

student["city"] = "Astana"
print(student["name"])          # Aliya
print(student.get("email"))     # None

for key, value in student.items():
    print(key, value)</code></pre>
<p>Reading a key that does not exist with square brackets raises KeyError. The method get returns None or a default value instead. Since Python 3.7 a dictionary keeps the order in which the keys were added.</p>$html$,
        2,
        (SELECT ch.id
         FROM chapters ch
                  JOIN courses c ON c.id = ch.course_id
         WHERE c.name = 'Python Developer'
           AND ch.name = 'Python Data Types'));
-- +goose StatementEnd

-- +goose StatementBegin
INSERT INTO lessons (name, description, content, "order", chapter_id)
VALUES ('Conditional Statements in Python',
        'The if, elif and else statements and the importance of indentation.',
        $html$<p>The if statement runs a block of code when a condition is true. The condition ends with a colon, and the block is marked with indentation. The standard is four spaces for every level.</p>
<pre><code>temperature = 25

if temperature &gt; 30:
    print("hot")
elif temperature &gt; 15:
    print("warm")
else:
    print("cold")</code></pre>
<p>The branch elif is a short form of else if. There can be any number of elif branches, but only the first one with a true condition is executed. The else branch is optional.</p>
<p>Indentation is a part of the syntax in Python. If the lines of one block have a different number of spaces, the interpreter raises IndentationError.</p>
<h3>Logical operators and truthiness</h3>
<p>Conditions are combined with the words and, or and not. Besides False, the values None, 0, an empty string and empty collections are also treated as false, so a check for an empty list can be written very shortly:</p>
<pre><code>items = []

if not items:
    print("the list is empty")</code></pre>
<p>For a simple choice between two values there is a conditional expression: status = "adult" if age &gt;= 18 else "minor".</p>$html$,
        1,
        (SELECT ch.id
         FROM chapters ch
                  JOIN courses c ON c.id = ch.course_id
         WHERE c.name = 'Python Developer'
           AND ch.name = 'Control Flow in Python'));
-- +goose StatementEnd

-- +goose StatementBegin
INSERT INTO lessons (name, description, content, "order", chapter_id)
VALUES ('Loops in Python',
        'The for and while loops, the range function, break and continue.',
        $html$<p>Python has two kinds of loops. The for loop goes through the elements of a sequence, and the while loop repeats a block as long as a condition stays true.</p>
<h3>The for loop</h3>
<pre><code>for language in ["Go", "Python", "Java"]:
    print(language)

for i in range(3):
    print(i)   # 0, 1, 2</code></pre>
<p>The function range(n) produces numbers from 0 to n - 1. It also accepts a start value and a step: range(2, 10, 2) gives 2, 4, 6, 8. When both the index and the element are needed, use enumerate.</p>
<h3>The while loop</h3>
<pre><code>count = 3

while count &gt; 0:
    print(count)
    count -= 1</code></pre>
<p>It is important to change the variable from the condition inside of the loop, otherwise the loop never ends.</p>
<h3>break and continue</h3>
<p>The statement break stops the loop immediately, and continue skips the rest of the current iteration:</p>
<pre><code>for n in range(10):
    if n % 2 == 0:
        continue
    if n &gt; 7:
        break
    print(n)   # 1, 3, 5, 7</code></pre>$html$,
        2,
        (SELECT ch.id
         FROM chapters ch
                  JOIN courses c ON c.id = ch.course_id
         WHERE c.name = 'Python Developer'
           AND ch.name = 'Control Flow in Python'));
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM lessons
WHERE chapter_id IN (SELECT ch.id
                     FROM chapters ch
                              JOIN courses c ON c.id = ch.course_id
                     WHERE c.name = 'Python Developer');
-- +goose StatementEnd
