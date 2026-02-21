# alphamaker

Replaces the most common color in a PNG with transparency. Useful for removing solid backgrounds from logos and sprites.

## Before / After

| Input                             | Output                    |
| --------------------------------- | ------------------------- |
| ![before](assets/logo-opaque.png) | ![after](assets/logo.png) |

## Usage

```
alphamaker [--tolerance N] <input.png>
```

The file is modified in place.

`--tolerance` (`-t`) sets the maximum Euclidean RGB distance from the dominant color that still counts as a match. Default is 0 (exact match only). Range: 0–255.

## Build

```
go build -o alphamaker .
```

## Example

```
$ ./alphamaker testdata/test.png
Dominant color: #282C34 (appeared 60340 times)
Made 60340 of 111908 pixels transparent (53.9%)

$ ./alphamaker -t 30 testdata/test.png
Dominant color: #282C34 (appeared 60340 times)
Made 60350 of 111908 pixels transparent (53.9%)
```

## License

BSD 2-Clause. See [LICENSE](LICENSE).
