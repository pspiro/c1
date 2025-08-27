package lib

import (
	"bufio"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"os"
	"strconv"
)

/* how to templates
func add[T int | float64](a T, b T) T {
	return a + b
}
func Add[T int | float64](a T, b T) T {
	return a + b
}
*/

func Str(obj any) string {
	return fmt.Sprintf("%v", obj)
}

func ToFloat(text string) float64 {
	val, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return 0
	}
	return val
}

// ReadFileToLines reads a file and returns its contents as a slice of strings
func ReadFileToLines(filename string) ([]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = file.Close()
	}()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	return lines, scanner.Err()
}

// parse() reads json from the http request and populates the retVal object
func Parse(r *http.Request, retVal any) {
	if err := json.NewDecoder(r.Body).Decode(retVal); err != nil {
		panic("Invalid json or type mismatch")
	}
}

// nextInt returns a random int >= 0 and < max
func NextInt(max int) int {
	num, _ := rand.Int(rand.Reader, big.NewInt(int64(max-1)))
	return int(num.Int64())
}

// add() creates a new slice (if necessary) and adds the item
func Add[T any](slice *[]T, item T) {
	*slice = append(*slice, item)
}
