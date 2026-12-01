-- +goose Up
-- +goose StatementBegin
INSERT INTO courses (name, description)
VALUES ('Golang Developer',
        'A practical course for people who want to write backend services in Go. It starts with the syntax and the toolchain, then moves to control structures, functions and error handling, so that by the end a student can read and write idiomatic Go code.'),
       ('Python Developer',
        'An introduction to programming with Python. The course covers the interpreter, built-in data types, conditions and loops. It is aimed at beginners who want a solid base before moving to web development or data analysis.'),
       ('Java Developer',
        'The course explains the Java platform, the type system and the object-oriented approach. Students learn how the JVM runs a program, how to describe classes and how inheritance and polymorphism help to organise a large code base.');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM courses WHERE name IN ('Golang Developer', 'Python Developer', 'Java Developer');
-- +goose StatementEnd
