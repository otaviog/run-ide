package dap

import (
	"fmt"
	"log/slog"
	"net"
	"os/exec"
	"strconv"

	"run-ide/internal/program"
)

type DapServer struct {
	port           int
	cmd            *exec.Cmd
	conn           net.Conn
	requestBuilder RequestBuilder
	seq            int
}

const clientID string = "run-ide"

func LaunchServer(port int) (*DapServer, error) {
	cmd := exec.Command("lldb-dap", "--port", strconv.Itoa(port))
	if err := cmd.Run(); err != nil {
		return nil, err
	}

	conn, err := net.Dial("tcp", fmt.Sprintf("localhost:%d", port))
	if err != nil {
		slog.Error("Failed to connect to DAP server", "error", err)
		cmd.Cancel()
		return nil, err
	}

	server := DapServer{
		port: port,
		cmd:  cmd,
		conn: conn,
	}

	if err := server.sendInitialLLDBRequest(); err != nil {
		cmd.Cancel()
		conn.Close()
		return nil, err
	}

	return &server, nil
}

func (s DapServer) StopServer() error {
	s.conn.Close()
	return s.cmd.Cancel()
}

func (s DapServer) sendInitialLLDBRequest() error {
	request := InitializeDapRequest(clientID)
	err := s.sendRequest(request)
	if err != nil {
		slog.Error("Failed to send initial request to DAP server", "error", err)
	}
	return err
}

func (s DapServer) Launch(program program.Program) error {
	return s.sendRequest(LaunchRequest(program.Path, program.Cwd))
}

func (s *DapServer) sendRequest(request Request) error {
	request.Seq = s.seq
	_, err := s.conn.Write(s.requestBuilder.BuildRequest(request))
	if err != nil {
		slog.Error("Failed to send initial request to DAP server", "error", err)
	}

	s.seq += 1
	return err
}
