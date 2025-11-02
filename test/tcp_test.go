package test

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"testing"
)

func TestTcp(t *testing.T) {
	listen, err := net.Listen("tcp", ":2233")
	if err != nil {
		return
	}
	accept, err := listen.Accept()
	if err != nil {
		return
	}
	for {
		_, err = accept.Read(make([]byte, 1024))
		if err == io.EOF {
			break
		}
		if err != nil {
			panic(err)
		}
	}
}

func TestClient(t *testing.T) {
	conn, err := net.Dial("tcp", "127.0.0.1:2233")
	if err != nil {
		return
	}
	fmt.Println(conn)
}

func TestJson(t *testing.T) {
	marshal, err := json.Marshal(1)
	if err != nil {
		return
	}
	fmt.Println(string(marshal))
}
