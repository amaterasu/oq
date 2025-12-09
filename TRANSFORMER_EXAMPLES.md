# Transformer Output Examples

This document shows example outputs from each transformer for the same endpoint.

## Example Endpoint

```yaml
paths:
  /api/users/{id}:
    put:
      operationId: updateUser
      parameters:
        - name: id
          in: path
          required: true
          schema:
            type: string
      requestBody:
        required: true
        content:
          application/json:
            schema:
              type: object
              properties:
                name:
                  type: string
                email:
                  type: string
      security:
        - bearerAuth: []
      responses:
        '200':
          description: Success
```

## curl Transformer

```bash
curl -X PUT 'https://api.example.com/api/users/{id}' \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer YOUR_TOKEN' \
  -d '{"name":"string","email":"string"}'
```

**Features:**
- Standard curl syntax
- Widely supported
- Easy to copy/paste into terminals
- Headers with `-H` flag
- Request body with `-d` flag

## HTTPie Transformer

```bash
http PUT https://api.example.com/api/users/{id} \
  'Authorization:Bearer YOUR_TOKEN' \
  --raw '{"name":"string","email":"string"}'
```

**Features:**
- More concise syntax
- Human-friendly output
- Automatic JSON handling
- Simpler header syntax
- Better for interactive use

## Comparison

| Feature | curl | HTTPie |
|---------|------|--------|
| Syntax | Traditional, verbose | Modern, concise |
| JSON handling | Manual with `-d` | Automatic |
| Headers | `-H 'Key: Value'` | `'Key:Value'` |
| Method | `-X METHOD` | `METHOD` (more natural) |
| Default content-type | None | application/json |
| Learning curve | Steeper | Gentler |
| Availability | Universal | Needs installation |

## When to Use Each

### Use curl when:
- Working on systems where HTTPie isn't installed
- Writing scripts that need maximum compatibility
- Working with legacy systems
- Need to ensure the command works everywhere

### Use HTTPie when:
- Developing locally with modern tools
- Want more readable commands
- Testing APIs interactively
- Prefer cleaner syntax

## Future Transformers

Potential future additions:
- **wget** - For downloading responses
- **Postman** - For importing into Postman
- **Insomnia** - For importing into Insomnia
- **REST Client** - For VS Code REST Client extension
- **fetch** - JavaScript fetch API
- **axios** - JavaScript axios library
- **requests** - Python requests library
