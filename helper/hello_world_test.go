package helper

import (
	"fmt"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func BenchmarkTable(b *testing.B) {
	benchmarks := []struct {
		name    string
		request string
	}{
		{
			name:    "Aji",
			request: "Aji",
		},
		{
			name:    "Budi",
			request: "Budi",
		},
	}

	for _, benchmark := range benchmarks {
		b.Run(benchmark.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				HelloWorld(benchmark.request)
			}
		})
	}
}

func BenchmarkSub(b *testing.B) {
	b.Run("Aji", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			HelloWorld("Aji")
		}
	})
	b.Run("Budi", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			HelloWorld("Budi")
		}
	})
}

func BenchmarkHelloWorld(b *testing.B) {
	for i := 0; i < b.N; i++ {
		HelloWorld("Aji adajdhad akdjad akdjabd kadjad akn")
	}
}

func TestTableTest(t *testing.T) {
	tests := []struct {
		name     string
		request  string
		expected string
	}{
		{
			name:     "Test for Aji",
			request:  "Aji",
			expected: "Hello Aji!",
		},
		{
			name:     "Test for Budi",
			request:  "Budi",
			expected: "Hello Budi!",
		},
		{
			name:     "Test for Cici",
			request:  "Cici",
			expected: "Hello Cici!",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := HelloWorld(test.request)
			require.Equal(t, test.expected, result, "they should be equal")
			fmt.Printf("%s executed successfully\n", test.name)
		})
	}
}

func TestSubTest(t *testing.T) {
	t.Run("Aji", func(t *testing.T) {
		result := HelloWorld("Aji")
		require.Equal(t, "Hello Aji!", result, "they should be equal")
		fmt.Println("Subtest Aji executed successfully")
	})

	t.Run("Budi", func(t *testing.T) {
		result := HelloWorld("Budi")
		require.Equal(t, "Hello Budi!", result, "they should be equal")
		fmt.Println("Subtest Budi executed successfully")
	})
}

func TestMain(m *testing.M) {
	fmt.Println("Before Unit Test")	
	m.Run()
	fmt.Println("After Unit Test")
}

func TestSkip(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Cannot run on Windows OS")
	}
	
	result := HelloWorld("World")
	if result != "Hello World!" {
		t.Errorf("HelloWorld() = %q; want %q", result, "Hello World!")
	}
	fmt.Println("TestSkip executed successfully")
}


func TestHelloWorldRequire(t *testing.T) {
	result := HelloWorld("World")
	require.Equal(t, "Hello World!", result, "they should be equal")
	fmt.Println("TestHelloWorldRequire executed successfully")
}
func TestHelloWorldAssert(t *testing.T) {
	result := HelloWorld("World")
	assert.Equal(t, "Hello World!", result, "they should be equal")
	fmt.Println("TestHelloWorldAssert executed successfully")
}

func TestHelloWorld(t *testing.T) {
	result := HelloWorld("World")
	if result != "Hello World!" {
		t.Errorf("HelloWorld() = %q; want %q", result, "Hello World!")
		// t.Fail()
	}
	fmt.Println("TestHelloWorld executed successfully")
}

func TestHelloWorldAji(t *testing.T) {
	result := HelloWorld("Aji")
	if result != "Hello Aji!" {
		t.Errorf("HelloWorld() = %q; want %q", result, "Hello Aji!")
		// t.FailNow()
	}
	fmt.Println("TestHelloWorldAji executed successfully")
}