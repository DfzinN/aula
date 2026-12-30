# 15 — Arquivos e JSON

## Arquivos — o jeito fácil

```go
// Escrever (cria ou sobrescreve)
err := os.WriteFile("nota.txt", []byte("olá\n"), 0644)

// Ler tudo de uma vez
dados, err := os.ReadFile("nota.txt")
fmt.Println(string(dados))
```

`0644` = permissão (dono lê/escreve, outros só leem). Use sempre esse para arquivos comuns.

## Arquivos grandes — linha por linha

```go
f, err := os.Open("grande.txt")
if err != nil { return err }
defer f.Close()

scanner := bufio.NewScanner(f)
for scanner.Scan() {
	linha := scanner.Text()
	fmt.Println(linha)
}
if err := scanner.Err(); err != nil { return err }
```

## Adicionar no fim do arquivo (append)

```go
f, err := os.OpenFile("log.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
defer f.Close()
fmt.Fprintln(f, "nova linha")
```

## Outras operações úteis

```go
os.Remove("a.txt")                 // apagar
os.MkdirAll("pasta/sub", 0755)     // criar pastas
os.Rename("a.txt", "b.txt")        // renomear/mover
filepath.Join("pasta", "a.txt")    // monta caminho certo em qualquer SO
_, err := os.Stat("a.txt")
errors.Is(err, os.ErrNotExist)     // arquivo existe?
```

## JSON

Pacote `encoding/json`. Funciona com **structs + tags**:

```go
type Produto struct {
	ID      int      `json:"id"`
	Nome    string   `json:"nome"`
	Preco   float64  `json:"preco"`
	Tags    []string `json:"tags,omitempty"` // omitido se vazio
	interno string                           // minúsculo = IGNORADO pelo JSON
}
```

⚠️ Campos com letra **minúscula** não aparecem no JSON (o pacote json não consegue vê-los).

### Struct → JSON (Marshal)

```go
p := Produto{ID: 1, Nome: "Café", Preco: 12.5}
b, err := json.Marshal(p)                 // {"id":1,"nome":"Café","preco":12.5}
b, err := json.MarshalIndent(p, "", "  ") // bonito, com indentação
```

### JSON → Struct (Unmarshal)

```go
var p Produto
err := json.Unmarshal([]byte(`{"id":2,"nome":"Chá"}`), &p)  // note o &
```

### JSON desconhecido

```go
var m map[string]any
json.Unmarshal(dados, &m)
```

Números viram `float64` nesse caso.

### Encoder/Decoder (streams: arquivos, HTTP)

```go
json.NewEncoder(os.Stdout).Encode(p)   // escreve direto
json.NewDecoder(r.Body).Decode(&p)     // lê direto (muito usado em APIs)
```

## Exercícios

1. Escreva 3 linhas num arquivo e leia de volta linha por linha numerando.
2. Crie um `[]Produto`, salve em `produtos.json` com indentação, leia de volta e imprima o total dos preços.
3. Adicione um campo com `json:"-"` e confira que ele não aparece.
4. Leia um JSON qualquer em `map[string]any` e imprima as chaves.
