package helper

import (
	"fmt"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func BenchmarkHelloWorld(b *testing.B){
	for i := 0; i < b.N; i++ {
		sayHello("World")
	}
}

func BenchmarkSub(b *testing.B){
	b.Run("World", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
		sayHello("World")
	}
	})
	b.Run("Kurniawan", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
		sayHello("Kurniawan")
	}
	})
}

func BenchmarkTable(b *testing.B){
	benchmarks := []struct{
		Name string
		Request string
	}{
		{
			Name: "Kurniawan",
			Request: "Kurniawan",
		},
		{
			Name: "World",
			Request: "World",
		},
	}
	for _, benchmark := range benchmarks{
		b.Run(benchmark.Name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				sayHello(benchmark.Request)
			}
		})
	}
}

func TestTableSayHello(t *testing.T){
	tests := []struct{
		name string
		request string
		expected string
	}{
		{
			name: "Kurniawan",
			request: "Kurniawan",
			expected: "Hello Kurniawan",
		},
		{
			name: "Awo",
			request: "Awo",
			expected: "Hello Kurniawan",
		},
	}

	for _, test := range tests{
		t.Run(test.name, func(t *testing.T) {
			result := sayHello(test.request)
			assert.Equal(t, test.expected, result)
		})
	}
}

func TestSubTest(t *testing.T){
	t.Run("Eko", func(t *testing.T) {
		result := sayHello("Eko")
		assert.Equal(t, "Hello Eko", result, "Result must be hello kurniawan")
	})
	t.Run("Kurniawan", func(t *testing.T) {
		result := sayHello("Kurniawan")
		assert.Equal(t, "Hello Kurniawan", result, "Result mus be hello kurniawan")
	})
}

func TestMain(m *testing.M){
	fmt.Println("Before Unit Test")

	m.Run()

	fmt.Println("After Unit Test")
}

func TestSkip(t *testing.T){
	if runtime.GOOS == "darwin" {
		t.Skip("Can't run on windows")
	}
	result := sayHello("Kurniawan")
	require.Equal(t, "Hello Kurniawan", result, "Result mus be hello kurniawan")
}

func TestSayHelloAssert(t *testing.T) {
	result := sayHello("Kurniawan")
	assert.Equal(t, "Hello Kurniawan", result, "Result mus be hello kurniawan")
}

func TestSayHello(t *testing.T){
	result := sayHello("Awo")

	if result != "Hello Awo" {
		t.Error("Result must be Hello Awo")
	}
}
func TestSayHelloKurniawan(t *testing.T){
	result := sayHello("Kurniawan")

	if result != "Hello Kurniawan" {
		t.Fatal("Result must be hello kurniawan")
	}
}