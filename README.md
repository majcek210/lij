<img src="assets/main.png" width=120 height=120>


# lij 
A lij programing language is a programing language with simple syntax that is easy to learn!
I don't know what the main purpose of this language yet (:

Only **basics** of the language is implemented. All design ideas/rules have not been implented becaouse i could not fit all of that in 1 week. (will be added soon).
Not implemented yet: bring, pub/loc across files, null, warn/error and lij check.

For design decisions see: notes/DESIGN.md
For language examples see: notes/example.lij (more will be addeed s)

```
function add(int a, int b) >> (int result) {
    out a + b
}
println("1 + 2 = " + str(add(1, 2)))
```

## DOCS
Offical documentation is coming soon.

## EXAMPLES
You have examples in examples/ folder you can run them with for example:
```
.\lij run ..\examples\test.lij
```
## WORK ON IT YOUSELF
Needs Go 1.22 or newer.
```
git clone https://github.com/majcek210/lij.git
cd lij/src
go build


```
### AI USAGE
AI helped me plan the project and review/fix my code. The language design and the code are written by me.
### NOTE FOR REVIEWERS
Comments are for my better understanding and NOT signs of AI use.