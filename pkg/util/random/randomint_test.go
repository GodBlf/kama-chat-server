package random

import (
	"fmt"
	"testing"
)

func TestRandom(t *testing.T) {
	str := GetNowAndLenRandomString(2)
	fmt.Println(str)
}
