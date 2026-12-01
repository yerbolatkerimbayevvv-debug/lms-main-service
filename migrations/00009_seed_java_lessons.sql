-- +goose Up
-- +goose StatementBegin
INSERT INTO lessons (name, description, content, "order", chapter_id)
VALUES ('Introduction to Java and the JVM',
        'How a Java program is compiled and executed, and what JDK, JRE and JVM mean.',
        $html$<p>Java is an object-oriented programming language developed by James Gosling and his team at Sun Microsystems. It was released in 1995, and since 2010 the platform has been maintained by Oracle.</p>
<p>The well-known motto of Java is "write once, run anywhere". Source code is not compiled into machine code of a specific processor. The compiler javac turns .java files into bytecode stored in .class files, and the bytecode is executed by the Java Virtual Machine (JVM). A JVM exists for every popular operating system, so the same compiled program works everywhere.</p>
<h3>JDK, JRE and JVM</h3>
<ul>
  <li>JVM runs the bytecode and manages memory with a garbage collector.</li>
  <li>JRE (Java Runtime Environment) is the JVM plus the standard class library. It is enough to run programs.</li>
  <li>JDK (Java Development Kit) adds the compiler and other tools. It is needed to develop programs.</li>
</ul>
<h3>The first program</h3>
<pre><code>public class Main {
    public static void main(String[] args) {
        System.out.println("Hello, World!");
    }
}</code></pre>
<p>All code in Java lives inside of classes. The name of a public class must be the same as the name of the file, here it is Main.java. The method main is the entry point of the program. The file is compiled with javac Main.java and started with java Main.</p>$html$,
        1,
        (SELECT ch.id
         FROM chapters ch
                  JOIN courses c ON c.id = ch.course_id
         WHERE c.name = 'Java Developer'
           AND ch.name = 'Java Basics'));
-- +goose StatementEnd

-- +goose StatementBegin
INSERT INTO lessons (name, description, content, "order", chapter_id)
VALUES ('Variables and Primitive Types',
        'Declaring variables, the eight primitive types and the difference from reference types.',
        $html$<p>Java is statically typed, so every variable has a type that is written before its name. The value can be assigned in the same line or later, but a local variable cannot be read before it gets a value.</p>
<pre><code>int age = 21;
double price = 99.90;
boolean active = true;
char grade = 'A';
String name = "Aliya";</code></pre>
<h3>Primitive types</h3>
<p>There are eight primitive types in Java:</p>
<ul>
  <li>byte, short, int and long are whole numbers of 8, 16, 32 and 64 bits.</li>
  <li>float and double are floating point numbers of 32 and 64 bits.</li>
  <li>char is a single 16-bit Unicode character.</li>
  <li>boolean has two values: true and false.</li>
</ul>
<p>A long literal ends with the letter L and a float literal with the letter f, for example 10000000000L and 3.14f.</p>
<h3>Reference types</h3>
<p>Everything else, including String, arrays and objects of any class, is a reference type. A variable of such a type stores not the object itself but a reference to it, and can be null. That is why strings are compared with the method equals and not with the operator ==, which compares references.</p>
<p>A variable declared with the keyword final cannot be reassigned. Since Java 10 the type of a local variable can be inferred with var: var count = 10;</p>$html$,
        2,
        (SELECT ch.id
         FROM chapters ch
                  JOIN courses c ON c.id = ch.course_id
         WHERE c.name = 'Java Developer'
           AND ch.name = 'Java Basics'));
-- +goose StatementEnd

-- +goose StatementBegin
INSERT INTO lessons (name, description, content, "order", chapter_id)
VALUES ('Classes and Objects',
        'Describing a class with fields, a constructor and methods, and creating objects.',
        $html$<p>A class is a template that describes the data and the behaviour of some entity. An object is a concrete instance created from this template. For example Course is a class, and the courses "Golang Developer" and "Java Developer" are objects.</p>
<pre><code>public class Course {
    private String name;
    private int lessonsCount;

    public Course(String name, int lessonsCount) {
        this.name = name;
        this.lessonsCount = lessonsCount;
    }

    public String getName() {
        return name;
    }

    public void addLesson() {
        lessonsCount++;
    }
}</code></pre>
<p>The variables name and lessonsCount are fields, they keep the state of an object. The constructor has the same name as the class and is called when an object is created. The keyword this refers to the current object and helps to separate a field from a parameter with the same name.</p>
<h3>Creating an object</h3>
<pre><code>Course course = new Course("Java Developer", 24);
course.addLesson();
System.out.println(course.getName());</code></pre>
<h3>Encapsulation</h3>
<p>The fields are marked as private, so they cannot be changed from other classes directly. Access goes through public methods such as getName. This principle is called encapsulation: the class decides itself how its data can be read and modified, and the inner details can be changed later without breaking the code that uses the class.</p>$html$,
        1,
        (SELECT ch.id
         FROM chapters ch
                  JOIN courses c ON c.id = ch.course_id
         WHERE c.name = 'Java Developer'
           AND ch.name = 'Object-Oriented Programming in Java'));
-- +goose StatementEnd

-- +goose StatementBegin
INSERT INTO lessons (name, description, content, "order", chapter_id)
VALUES ('Inheritance and Polymorphism',
        'Reusing code with extends, overriding methods and working with objects through a common type.',
        $html$<p>Inheritance lets a class take the fields and methods of another class and add something of its own. The parent is called a superclass and the child is a subclass. In Java a class can extend only one class.</p>
<pre><code>public class User {
    protected String name;

    public User(String name) {
        this.name = name;
    }

    public String describe() {
        return "User " + name;
    }
}

public class Teacher extends User {
    public Teacher(String name) {
        super(name);
    }

    @Override
    public String describe() {
        return "Teacher " + name;
    }
}</code></pre>
<p>The call super(name) runs the constructor of the superclass. The annotation @Override tells the compiler that the method replaces a method of the parent, and the compiler reports an error if the signature does not match.</p>
<h3>Polymorphism</h3>
<p>An object of a subclass can be used wherever the superclass is expected. Which version of the method is called depends on the real type of the object and is decided while the program is running:</p>
<pre><code>User[] users = { new User("Dana"), new Teacher("Arman") };

for (User user : users) {
    System.out.println(user.describe());
}
// User Dana
// Teacher Arman</code></pre>
<p>Thanks to polymorphism the loop does not need to know about every subclass. A new type of user can be added later, and this code keeps working without changes.</p>$html$,
        2,
        (SELECT ch.id
         FROM chapters ch
                  JOIN courses c ON c.id = ch.course_id
         WHERE c.name = 'Java Developer'
           AND ch.name = 'Object-Oriented Programming in Java'));
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM lessons
WHERE chapter_id IN (SELECT ch.id
                     FROM chapters ch
                              JOIN courses c ON c.id = ch.course_id
                     WHERE c.name = 'Java Developer');
-- +goose StatementEnd
