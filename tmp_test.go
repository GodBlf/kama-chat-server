package kama_chat_server

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"testing"
)

type car struct {
	lunzi string
	engin int
}

type human struct {
	head  string
	body  string
	hands string
	feet  string
}

func TestTmp(t *testing.T) {
	in := bufio.NewScanner(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	for i := 0; i < 3; i++ {
		in.Scan()
		strconv.Atoi(in.Text())
		fmt.Fprintln(out)
	}

}
