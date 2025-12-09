# Transformer Architecture Overview

```
┌─────────────────────────────────────────────────────────────┐
│                         User Input                           │
│                     (Press 'r' on endpoint)                  │
└────────────────────────────┬────────────────────────────────┘
                             │
                             ▼
┌─────────────────────────────────────────────────────────────┐
│                          Model                               │
│  ┌────────────────────────────────────────────────────┐     │
│  │          TransformerRegistry                        │     │
│  │  ┌──────────────────────────────────────────┐      │     │
│  │  │  transformers: []Transformer             │      │     │
│  │  │  current: int                            │      │     │
│  │  └──────────────────────────────────────────┘      │     │
│  │                                                     │     │
│  │  Methods:                                          │     │
│  │  - Current() Transformer                           │     │
│  │  - Next()                                          │     │
│  │  - Previous()                                      │     │
│  └────────────────────────────────────────────────────┘     │
└────────────────────────────┬────────────────────────────────┘
                             │
                             ▼
┌─────────────────────────────────────────────────────────────┐
│                    Transformer Interface                     │
│  ┌────────────────────────────────────────────────────┐     │
│  │  Name() string                                      │     │
│  │  Transform(endpoint, doc) string                   │     │
│  └────────────────────────────────────────────────────┘     │
└───────────────┬─────────────────────────────┬───────────────┘
                │                             │
       ┌────────▼────────┐           ┌────────▼────────┐
       │                 │           │                 │
┌──────┴───────────┐ ┌───┴──────────────┐ ┌──────────┴─────────┐
│ CurlTransformer  │ │ HTTPieTransformer│ │  YourTransformer   │
│                  │ │                  │ │    (future)        │
│ Name: "curl"     │ │ Name: "HTTPie"   │ │ Name: "..."        │
│                  │ │                  │ │                    │
│ Transform():     │ │ Transform():     │ │ Transform():       │
│  - Build curl    │ │  - Build http    │ │  - Build custom    │
│    command       │ │    command       │ │    command         │
│  - Add headers   │ │  - Add headers   │ │  - Add headers     │
│  - Add body      │ │  - Add body      │ │  - Add body        │
└──────────────────┘ └──────────────────┘ └────────────────────┘
         │                     │                      │
         └─────────────────────┴──────────────────────┘
                               │
                               ▼
                    ┌──────────────────────┐
                    │   Generated Command   │
                    │  (displayed in modal) │
                    └──────────────────────┘
                               │
                     ┌─────────┴─────────┐
                     │                   │
              ┌──────▼──────┐    ┌──────▼──────┐
              │  Press 't'  │    │  Press 'y'  │
              │   Cycle     │    │    Copy     │
              │ Transformer │    │  Clipboard  │
              └─────────────┘    └─────────────┘
```

## Key Design Patterns

1. **Strategy Pattern**: Different transformers encapsulate different algorithms
2. **Registry Pattern**: TransformerRegistry manages transformer instances
3. **Open/Closed Principle**: Open for extension (add transformers), closed for modification

## Data Flow

1. User presses `r` on an endpoint
2. Model calls `transformers.Current().Transform(endpoint, doc)`
3. Current transformer generates the command string
4. Command is displayed in modal
5. User can:
   - Press `t` to cycle to next transformer (regenerates output)
   - Press `y` to copy to clipboard
   - Press `Esc` to close

## Adding a New Transformer

```go
// 1. Implement the Transformer interface
type WgetTransformer struct{}

func (t *WgetTransformer) Name() string {
    return "wget"
}

func (t *WgetTransformer) Transform(ep endpoint, doc *v3.Document) string {
    // Your implementation here
    return "wget ..."
}

// 2. Register it
func NewTransformerRegistry() *TransformerRegistry {
    return &TransformerRegistry{
        transformers: []Transformer{
            &CurlTransformer{},
            &HTTPieTransformer{},
            &WgetTransformer{},  // Add here
        },
        current: 0,
    }
}
```

That's it! Zero changes to the Model or View code needed.
