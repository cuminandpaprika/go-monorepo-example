## goh3

This is an experimental Go native [h3](https://www.uber.com/en-CA/blog/h3/) build using ccgo.
It proves itself to be very useful since it does not require CGO.

It used in https://github.com/akhenakh/geo-bento.


## Code Generation

This library uses [ccgo v4](https://pkg.go.dev/modernc.org/ccgo/v4) to transpile the H3 C library to pure Go.

To regenerate the code:
```
make generate
```

The generator will automatically download the H3 source, build it, and generate the Go bindings.

