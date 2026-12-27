package clamavtest

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"os"
	"sync/atomic"
	"testing"
)

const Marker = "parcel-synthetic-malware"

func EICAR() string {
	return `X5O!P%@AP[4\PZX54(P^)7CC)7}$` + `EICAR-STANDARD-ANTIVIRUS-` + `TEST-FILE!$H+H*`
}

func Address(t testing.TB) string {
	t.Helper()
	address := os.Getenv("PARCEL_TEST_CLAMAV_ADDR")
	if address == "" {
		if testing.Short() {
			t.Skip("integration test")
		}
		t.Fatal("PARCEL_TEST_CLAMAV_ADDR is not set; run with -short to skip integration tests")
	}
	return address
}

type Fake struct {
	Addr   string
	Down   atomic.Bool
	Reply  atomic.Value
	During atomic.Value
	Scans  atomic.Int64
}

func Start(t testing.TB) *Fake {
	t.Helper()
	listener, err := new(net.ListenConfig).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	f := &Fake{Addr: listener.Addr().String()}
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go f.serve(conn)
		}
	}()
	return f
}

func (f *Fake) serve(conn net.Conn) {
	defer conn.Close()
	if f.Down.Load() {
		return
	}
	in := bufio.NewReader(conn)
	command, err := in.ReadString(0)
	if err != nil {
		return
	}
	if command == "zVERSION\x00" {
		fmt.Fprint(conn, "ClamAV 0.0.0-fake\x00")
		return
	}
	var content bytes.Buffer
	for {
		var size uint32
		if binary.Read(in, binary.BigEndian, &size) != nil {
			return
		}
		if size == 0 {
			break
		}
		if _, err := io.CopyN(&content, in, int64(size)); err != nil {
			return
		}
	}
	f.Scans.Add(1)
	if during, ok := f.During.Load().(func()); ok {
		during()
	}
	reply := "stream: OK"
	if bytes.Contains(content.Bytes(), []byte(Marker)) {
		reply = "stream: Parcel.Synthetic FOUND"
	}
	if fixed, ok := f.Reply.Load().(string); ok {
		reply = fixed
	}
	fmt.Fprint(conn, reply+"\x00")
}
