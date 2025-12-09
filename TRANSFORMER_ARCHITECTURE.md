# Transformer Architecture

The transformer system provides a flexible and extensible way to convert OpenAPI endpoints into different command formats (curl, HTTPie, etc.).

## Architecture

### Core Components

1. **Transformer Interface** (`transformer.go`)
   - Defines the contract for all transformers
   - Methods:
     - `Name() string` - Returns the display name
     - `Transform(endpoint, doc) string` - Converts endpoint to command

2. **TransformerRegistry** (`transformer.go`)
   - Manages all available transformers
   - Handles cycling between transformers
   - Methods:
     - `Current()` - Get the current transformer
     - `Next()` - Cycle to next transformer
     - `Previous()` - Cycle to previous transformer

3. **Built-in Transformers**
   - `CurlTransformer` - Generates curl commands
   - `HTTPieTransformer` - Generates HTTPie commands

## Usage

### For Users

1. Press `r` on any endpoint to open the transformer modal
2. Press `t` to cycle through available transformers (curl → HTTPie → curl...)
3. Press `y` to copy the current command to clipboard
4. Press `Esc` to close the modal

### Adding New Transformers

To add a new transformer, follow these steps:

#### 1. Create a new transformer struct in `transformer.go`:

```go
// MyNewTransformer generates commands for MyTool
type MyNewTransformer struct{}

func (t *MyNewTransformer) Name() string {
    return "MyTool"
}

func (t *MyNewTransformer) Transform(ep endpoint, doc *v3.Document) string {
    var output strings.Builder
    
    // Build your command format here
    output.WriteString("mytool ")
    output.WriteString(ep.method)
    output.WriteString(" ")
    
    // Add URL
    baseURL := "https://api.example.com"
    if len(doc.Servers) > 0 {
        baseURL = doc.Servers[0].URL
    }
    output.WriteString(baseURL + ep.path)
    
    // Add headers, body, etc.
    // ... your implementation
    
    return output.String()
}
```

#### 2. Register it in `NewTransformerRegistry()`:

```go
func NewTransformerRegistry() *TransformerRegistry {
    return &TransformerRegistry{
        transformers: []Transformer{
            &CurlTransformer{},
            &HTTPieTransformer{},
            &MyNewTransformer{},  // Add your transformer here
        },
        current: 0,
    }
}
```

That's it! Your new transformer will automatically be available in the cycling menu.

## Design Principles

1. **Separation of Concerns**: Each transformer is independent and self-contained
2. **Open/Closed Principle**: Easy to extend (add new transformers) without modifying existing code
3. **Interface-based Design**: All transformers implement the same interface
4. **Registry Pattern**: Centralized management of transformers
5. **No Dependencies Between Transformers**: Each transformer can be developed and tested independently

## Benefits

- **Easy to maintain**: Each transformer is in its own section
- **Easy to test**: Transformers can be unit tested independently
- **Easy to extend**: Adding new transformers requires minimal changes
- **Type-safe**: Compile-time checks ensure all transformers implement the interface
- **User-friendly**: Seamless switching between different output formats
