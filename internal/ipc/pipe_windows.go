// Package ipc connects a paired local adapter to the desktop over a Windows named pipe.
package ipc

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"net"
	"sync"
	"time"

	"github.com/Microsoft/go-winio"
	"github.com/ai-doubao/Portis-Go/internal/approval"
	"golang.org/x/sys/windows"
)

const (
	version   = 1
	frameSize = 128 * 1024
	ioTimeout = 3 * time.Second
)

type packet struct {
	Version int    `json:"version"`
	Method  string `json:"method"`
	Key     string `json:"key"`
	Line    string `json:"line,omitempty"`
}

type Response struct {
	approval.Reply
	Hosts []string `json:"hosts,omitempty"`
}

type answer struct {
	Version int `json:"version"`
	Response
}

type Client struct{ path string }

func Connect() (Client, error) {
	path, _, err := address()
	return Client{path: path}, err
}

func (c Client) Hosts(ctx context.Context, key string) (Response, error) {
	return c.call(ctx, packet{Version: version, Method: "hosts", Key: key})
}

func (c Client) Run(ctx context.Context, key, line string) (Response, error) {
	return c.call(ctx, packet{Version: version, Method: "run", Key: key, Line: line})
}

func (c Client) call(ctx context.Context, req packet) (Response, error) {
	dial, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	conn, err := winio.DialPipeContext(dial, c.path)
	if err != nil {
		return Response{}, errors.New("open Portis Desktop and try again")
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	conn.SetWriteDeadline(time.Now().Add(ioTimeout))
	if err = json.NewEncoder(conn).Encode(req); err != nil {
		return Response{}, errors.New("could not send the request to Portis Desktop")
	}
	conn.SetReadDeadline(time.Now().Add(approval.ApprovalTimeout + approval.CommandTimeout + 2*ioTimeout))
	var reply answer
	if err = readFrame(bufio.NewReaderSize(conn, frameSize), &reply); err != nil || reply.Version != version || reply.Status == "" {
		if ctx.Err() != nil {
			return Response{}, ctx.Err()
		}
		return Response{}, errors.New("Portis Desktop closed the connection or replied with an incompatible version")
	}
	return reply.Response, nil
}

type Server struct {
	listener net.Listener
	stop     context.CancelFunc
	done     chan struct{}
}

func Listen(manager *approval.Manager) (*Server, error) {
	path, sddl, err := address()
	if err != nil {
		return nil, err
	}
	return listen(path, sddl, manager)
}

func listen(path, sddl string, manager *approval.Manager) (*Server, error) {
	// go-winio rejects remote clients. The ACL restricts local clients to this user's SID.
	listener, err := winio.ListenPipe(path, &winio.PipeConfig{SecurityDescriptor: sddl})
	if err != nil {
		return nil, errors.New("could not open the local Portis pipe; check for another Portis Desktop window")
	}
	ctx, cancel := context.WithCancel(context.Background())
	s := &Server{listener: listener, stop: cancel, done: make(chan struct{})}
	go s.serve(ctx, manager)
	return s, nil
}

func (s *Server) Close() {
	s.stop()
	s.listener.Close()
	<-s.done
}

func (s *Server) serve(ctx context.Context, manager *approval.Manager) {
	var workers sync.WaitGroup
	defer close(s.done)
	defer workers.Wait()
	defer s.stop()
	slots := make(chan struct{}, 8)
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			return
		}
		select {
		case slots <- struct{}{}:
			workers.Go(func() {
				defer func() { <-slots }()
				handle(ctx, conn, manager)
			})
		default:
			conn.Close()
		}
	}
}

func handle(ctx context.Context, conn net.Conn, manager *approval.Manager) {
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	conn.SetReadDeadline(time.Now().Add(ioTimeout))
	reader := bufio.NewReaderSize(conn, frameSize)
	var req packet
	if err := readFrame(reader, &req); err != nil || req.Version != version {
		return
	}
	resp := Response{Reply: approval.Reply{Status: "invalid_request", Message: "unknown Portis request"}}
	switch req.Method {
	case "hosts":
		if hosts, ok := manager.ListHosts(req.Key); ok {
			resp = Response{Reply: approval.Reply{Status: "ok"}, Hosts: hosts}
		} else {
			resp.Reply = approval.Reply{Status: "denied", Message: "pair this adapter with Portis Desktop"}
		}
	case "run":
		job, cancel := context.WithCancel(ctx)
		defer cancel()
		conn.SetReadDeadline(time.Time{})
		go func() {
			// A request owns one pipe connection. Disconnects and extra data cancel it.
			reader.ReadByte()
			cancel()
		}()
		resp.Reply = manager.Submit(job, req.Key, req.Line)
	}
	conn.SetWriteDeadline(time.Now().Add(ioTimeout))
	json.NewEncoder(conn).Encode(answer{Version: version, Response: resp})
}

func readFrame(reader *bufio.Reader, dest any) error {
	data, err := reader.ReadSlice('\n')
	if err != nil {
		return err
	}
	return json.Unmarshal(data, dest)
}

func address() (path, securityDescriptor string, err error) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return "", "", errors.New("could not identify the current Windows user")
	}
	sid := user.User.Sid.String()
	return `\\.\pipe\portis-v1-` + sid, "D:P(A;;GA;;;" + sid + ")", nil
}
