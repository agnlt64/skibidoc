# autodoc generation tool

generate HTML documentation from comments. language agnostic, but comments must start with `//`.

## usage
```console
$ go build .
$ ./skibidoc lib.h out.html
```

## supported directives
```
@doc fn_name
@kind func
@desc function description
@param type name param description
```
only functions are supported at the moment.