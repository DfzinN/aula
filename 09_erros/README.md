# 09 — Tratamento de erros

## Filosofia: erro é um valor comum

Go **não tem try/catch**. Funções que podem falhar retornam um `error` como último valor. Você checa na hora:

```go
arquivo, err := os.Open("dados.txt")
if err != nil {
	return err   // ou trate: log, mensagem, valor padrão...
}
defer arquivo.Close()
```

Parece repetitivo no começo, mas deixa **explícito** onde cada coisa pode falhar.

## Criando erros

```go
errors.New("algo deu errado")
fmt.Errorf("usuário %d não encontrado", id)
```

## Embrulhando erros (wrap) com %w

Adiciona contexto sem perder o erro original:

```go
if err != nil {
	return fmt.Errorf("carregar config: %w", err)
}
// Mensagem final: "carregar config: open config.json: no such file or directory"
```

## Erros sentinela + errors.Is

Erros pré-definidos para comparar:

```go
var ErrNaoEncontrado = errors.New("não encontrado")

func buscar(id int) error {
	return fmt.Errorf("buscar %d: %w", id, ErrNaoEncontrado)
}

err := buscar(5)
if errors.Is(err, ErrNaoEncontrado) {   // funciona mesmo embrulhado
	fmt.Println("mostrar 404")
}
```

⚠️ Não compare com `==` quando o erro pode estar embrulhado. Use `errors.Is`.

## Erros personalizados + errors.As

Quando o erro precisa carregar dados:

```go
type ErroValidacao struct {
	Campo string
}
func (e *ErroValidacao) Error() string { return "campo inválido: " + e.Campo }

var ev *ErroValidacao
if errors.As(err, &ev) {
	fmt.Println("problema no campo", ev.Campo)
}
```

- `errors.Is` → "é **esse** erro?"
- `errors.As` → "é desse **tipo** de erro? me dá ele"

## panic e recover

`panic` = erro **grave**, o programa para. Use só para coisas que nunca deveriam acontecer (bug), não para erros esperados (arquivo não existe, input inválido).

```go
panic("isso nunca deveria acontecer")
```

`recover` captura um panic (só funciona dentro de `defer`):

```go
func seguro() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("recuperado:", r)
		}
	}()
	panic("boom")
}
```

Uso real: servidores HTTP usam recover para um request com bug não derrubar o servidor inteiro.

## Regras de ouro

1. **Nunca ignore erros** com `_` sem um bom motivo.
2. Adicione contexto ao subir o erro: `fmt.Errorf("fazendo X: %w", err)`.
3. Trate o erro **uma vez**: ou loga, ou retorna. Não os dois.
4. Mensagens de erro em minúscula e sem ponto final.

## Exercícios

1. Função `sacar(saldo, valor float64) (float64, error)` com erro sentinela `ErrSaldoInsuficiente`. Cheque com `errors.Is`.
2. Função `validarIdade(i int) error` que retorna `*ErroValidacao` se idade < 0 ou > 150. Use `errors.As`.
3. Tente abrir um arquivo que não existe e imprima o erro embrulhado com contexto.
4. Acesse um índice fora do slice dentro de uma função com `recover` e veja o programa continuar.
