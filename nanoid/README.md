# nanoid

A Go adaptation of [ai/nanoid](https://github.com/ai/nanoid) NPM. It generates compact, cryptographically random IDs using only the Go standard library.

| Function | Description |
| --- | --- |
| `New() (string, error)` | Generate a 21-character ID with the URL-safe default alphabet. |
| `Generate(alphabet string, size int) (string, error)` | Generate an ID with a custom alphabet and size. |

```go
import "github.com/github.com/junglerider/utils/nanoid"

id, err := nanoid.New()
if err != nil {
	// Handle the random source error.
}
_ = id

code, err := nanoid.Generate("0123456789abcdef", 16)
if err != nil {
	// Handle the validation or random source error.
}
_ = code
```

The default alphabet contains uppercase and lowercase English letters, digits, `-`, and `_`. Each default ID contains 126 random bits. Characters are selected uniformly, including for custom alphabets whose length is not a power of two.

Custom alphabets must contain 1 to 128 distinct ASCII characters. This is stricter than NanoID's custom-alphabet interface and does not guarantee URL-safe output. Size counts bytes and must be between zero and `MaxSize` (1,048,576), inclusive. A zero size produces an empty ID; a one-character alphabet produces a predictable ID. Invalid alphabets and sizes return `ErrInvalidAlphabet` and `ErrInvalidSize`, respectively.

IDs are not guaranteed unique. Collision risk increases with the number of IDs generated and decreases with alphabet size and ID length. For operations requiring uniqueness, enforce it in storage and retry on collision. Short or small-alphabet IDs may also be unsuitable as secrets.
