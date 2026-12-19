This file will be used to design our **lij** language.

So most of the languages need main() function we wont have that.

Top level statements run in order, top to bottom, like a script.
Functions can be hoisted (they can be called before the line they are defined on).
File extension is .lij

---
bring | used for importing other files due to safety. Example use  | bring "io/math"

    - loads io/math.lij, the path is relative to the file that has the bring line
    - there is no standard library, only your own files (print, println, warn, error and str are built in)
    - only pub things from the brought file can be used, and they are used with the file name in front:

        bring "io/math"
        println(str(math.add(1, 2)))

    - the name is the last part of the path (io/math -> math)
    - the top level code of a brought file runs only once, the first time it is brought
    - bringing the same file again does nothing
    - circular bring (a brings b, b brings a) is an error
    - a file can only use names from files it brought, there are no hidden globals. This is the "safety" part
---
types:
    - int (64 bit)
    - string
    - boolean
    - float (64 bit)
    - char
    - null

Type can be also defined like int || null which means that is is an int or null.
For now only the form "type || null" is allowed.

    - int can be used where a float is expected (it is widened), nothing else is converted automatically
    - types are checked when the program runs: on assignment, when passing arguments and on out
    - a declaration always needs a value, "int x" alone is not allowed. Use "int || null x -> null" if you want it empty
---
literals:
    - int:      1  42  -7
    - float:    1.5  0.25
    - string:   "hello"  with \n \t \" \\ as escapes
    - char:     'a'  with the same escapes
    - boolean:  true  false
    - null:     null
---
No statement terminator

A new line ends a statement, except when the line ends with an operator, "," , "(" , "{" or "->" . Then the statement continues on the next line.

So this is one statement:

    loc int total -> 1 +
        2

and this is two statements:

    loc int a -> 1
    loc int b -> 2
---
Operators and stuff: + - * / %, == != < > <= >= && || !

From highest to lowest priority:
    1.  ! and unary -
    2.  * / %
    3.  + -
    4.  < > <= >=
    5.  == !=
    6.  &&
    7.  ||
    ( ) can be used to change the order

    - + works on numbers, and on string + string (it joins them). To join a string with something else use str(x)
    - int / int gives an int (the decimal part is dropped). If one side is a float the result is a float
    - % works on ints only
    - && and || stop early (the right side is not evaluated if the left side already decides the result)
    - == and != work on two values of the same type (int and float can be compared with each other)
    - dividing by zero is a runtime error
    - the dot . is only used after a brought file name, like math.add(1, 2)
---
pub - if the variable/function can be imported with bring command from other files.
loc - can be only used in the file it was defined in.

pub and loc are only written at the top level of a file.
A top level thing without pub or loc is loc.
---
variable declaration:

    pub string variable -> "test"  |  definitionType variableType -> value

    "->" is used to assign stuff

    inside any { } (function, if, loop) there is no pub or loc, you just write the type:

        int x -> 0

    - a variable defined inside { } lives until the closing }
    - changing a variable later: x -> x + 1  (no type in front)
    - assigning to a variable that was never declared is an error
    - declaring the same name twice in the same place is an error, an inner { } can reuse a name from outside
    - assignment is a statement, not a value, so a -> b -> 3 is not allowed
    - using a variable before the line that declares it has run is a runtime error
---
functions

    pub/loc function functionName(valueType argument1, valueType argument2) >> (valueType result) {
        out result
    }

    - out is used as return. It takes any value or expression (out a + b) and the function ends right there
    - the name in >> (valueType result) is only for reading, the type is what counts
    - no >> part means the function returns nothing. A bare "out" can end it early
    - a function that has >> but reaches the end without out is a runtime error
    - arguments are checked against their types when the function is called
    - calling: functionName(1, 2), it can be a statement or a part of an expression
    - functions can call themselves (recursion)
---
comments can be written as ##

    ## this whole line is a comment
    int x -> 1 ## this part is a comment
---
conditions:
    if (condition) {
        ##code here
    } else(condition) {
        ## if we specifly the condition it checks
    } else {
        ## If none of the conditions are met and else is empty without () it's treated as true and everything else falls here.
    }

    - the condition must be a boolean, if (x) with an int is an error. Check null with x == null
    - else without () has to be the last one in the chain
    - ( ) around the condition and { } around the code are always needed
---
loops:
    loop(index, condition, increase) {
        ## code here
    }

    index is a declaration or an assignment that runs once at the start
    condition is checked before every round, the loop stops when it is false
    increase runs after every round and it is an assignment

        loop(int i -> 0, i < 10, i -> i + 1) {
            println(str(i))
        }

    - a variable declared in index only exists inside that loop
    - while form, only the condition:  loop(condition) { }
    - break stops the loop, continue jumps to the next round
---
console/print

print("Hello world!") or println("Hello world!")
warn("This is a warn message")
error("This was an error")

    - print writes the text, println writes the text and a new line
    - they take one value. To print something that is not a string use str(): println(str(5))
    - warn writes to stderr as "warn: message (file:line)" and the program goes on
    - error writes to stderr as "error: message (file:line)" and throws, the program stops with exit code 1
    - there is no catch yet, so a thrown error always stops the program
    - str(x) turns int, float, boolean, char and null into a string
---
errors

    - the whole file is read and checked for syntax mistakes before anything runs
    - every error shows file:line:column and a message, for example:  main.lij:4:9: expected ")"
    - runtime errors (wrong type, divide by zero, undeclared variable, ...) stop the program with exit code 1
---
keywords (can not be used as names)

    bring pub loc function out if else loop break continue
    int string boolean float char null true false
---
running

    lij run file.lij     | runs the file
    lij check file.lij   | only reads and checks the syntax, runs nothing
---
not in the first version (added later)

    - lists and maps
    - structs / custom types
    - a standard library
    - catching errors
    - functions as values / closures
    - const
---
example

    bring "util"

    pub function add(int a, int b) >> (int result) {
        out a + b
    }

    loc int total -> 0

    loop(int i -> 0, i < 5, i -> i + 1) {
        total -> total + add(i, 1)
    }

    if (total > 10) {
        println("big: " + str(total))
    } else {
        println("small: " + str(total))
    }