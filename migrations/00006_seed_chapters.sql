-- +goose Up
-- +goose StatementBegin
INSERT INTO chapters (name, description, "order", course_id)
VALUES ('Introduction to Go',
        'History of the language, its main ideas, installation of the toolchain and the first program.',
        1, (SELECT id FROM courses WHERE name = 'Golang Developer')),
       ('Variables and Data Types',
        'How to declare variables and constants and which basic types are available in Go.',
        2, (SELECT id FROM courses WHERE name = 'Golang Developer')),
       ('Control Structures',
        'Branching with if and switch and repeating code with the for loop.',
        3, (SELECT id FROM courses WHERE name = 'Golang Developer')),
       ('Functions',
        'Declaring functions, returning several values and the usual way of handling errors in Go.',
        4, (SELECT id FROM courses WHERE name = 'Golang Developer'));
-- +goose StatementEnd

-- +goose StatementBegin
INSERT INTO chapters (name, description, "order", course_id)
VALUES ('Getting Started with Python',
        'What Python is, where it is used and how to run the first script.',
        1, (SELECT id FROM courses WHERE name = 'Python Developer')),
       ('Python Data Types',
        'Numbers, strings and the most used collections: lists and dictionaries.',
        2, (SELECT id FROM courses WHERE name = 'Python Developer')),
       ('Control Flow in Python',
        'Conditional statements and loops, the role of indentation in Python code.',
        3, (SELECT id FROM courses WHERE name = 'Python Developer'));
-- +goose StatementEnd

-- +goose StatementBegin
INSERT INTO chapters (name, description, "order", course_id)
VALUES ('Java Basics',
        'The Java platform, the JVM, variables and primitive types.',
        1, (SELECT id FROM courses WHERE name = 'Java Developer')),
       ('Object-Oriented Programming in Java',
        'Classes, objects, inheritance and polymorphism.',
        2, (SELECT id FROM courses WHERE name = 'Java Developer'));
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM chapters
WHERE course_id IN (SELECT id FROM courses WHERE name IN ('Golang Developer', 'Python Developer', 'Java Developer'));
-- +goose StatementEnd
