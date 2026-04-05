package golangcontext

import (
	"context"
	"fmt"
	"testing"
)

func TestContecxt(t *testing.T) {
	background := context.Background()
	fmt.Println(background)

	todo := context.TODO()
	fmt.Println(todo)
}

func TestContextWithValue(t *testing.T) {
	contextA := context.Background()

	contextB := context.WithValue(contextA, "b", "B")
	contextC := context.WithValue(contextA, "c", "C")

	contextD := context.WithValue(contextB, "d", "D")
	contextE := context.WithValue(contextB, "e", "E")

	contextF := context.WithValue(contextC, "f", "F")

	contextG := context.WithValue(contextF, "g", "G")

	fmt.Println(contextA)
	fmt.Println(contextB)
	fmt.Println(contextC)
	fmt.Println(contextD)
	fmt.Println(contextE)
	fmt.Println(contextF)
	fmt.Println(contextG)

	fmt.Println(contextF.Value("f")) // F
	fmt.Println(contextF.Value("c")) // C --> Ambil Ke Parent
	fmt.Println(contextF.Value("b")) // <nil> Beda Parent
	fmt.Println(contextA.Value("b")) // <nil> Tidak bisa mengambil child

	fmt.Println(contextE.Value("d")) // <nil> tidak bisa ke siblings
}
