package dap

import (
	"errors"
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
	// Start, not Run: Run waits for lldb-dap to exit, which never happens while
	// it is serving.
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start lldb-dap: %w", err)
	}

	conn, err := net.Dial("tcp", fmt.Sprintf("localhost:%d", port))
	if err != nil {
		slog.Error("Failed to connect to DAP server", "error", err)
		logStopError(stopServer(cmd, nil))
		return nil, fmt.Errorf("connect to lldb-dap: %w", err)
	}

	server := DapServer{
		port: port,
		cmd:  cmd,
		conn: conn,
	}

	if err := server.sendInitialLLDBRequest(); err != nil {
		logStopError(stopServer(cmd, conn))
		return nil, err
	}

	return &server, nil
}

func (s *DapServer) Launch(prog program.Program) error {
	return s.sendRequest(LaunchRequest(prog.Path, prog.Cwd))
}

func (s *DapServer) StopServer() error {
	return stopServer(s.cmd, s.conn)
}

// logStopError reports a cleanup failure without hiding the error that caused
// the cleanup in the first place.
func logStopError(err error) {
	if err != nil {
		slog.Error("Failed to stop DAP server", "error", err)
	}
}

// stopServer closes the connection, when there is one, and terminates the
// lldb-dap process. cmd.Cancel is only populated by exec.CommandContext, so the
// process has to be signalled directly.
func stopServer(cmd *exec.Cmd, conn net.Conn) error {
	var connErr error
	if conn != nil {
		connErr = conn.Close()
	}

	if cmd.Process == nil {
		return connErr
	}
	if err := cmd.Process.Kill(); err != nil {
		return errors.Join(connErr, err)
	}

	_, err := cmd.Process.Wait()
	return errors.Join(connErr, err)
}

func (s *DapServer) sendInitialLLDBRequest() error {
	request := InitializeDapRequest(clientID)
	err := s.sendRequest(request)
	if err != nil {
		slog.Error("Failed to send initial request to DAP server", "error", err)
	}
	return err
}

func (s *DapServer) sendRequest(request Request) error {
	s.seq++
	request.Seq = s.seq

	payload, err := s.requestBuilder.BuildRequest(request)
	if err != nil {
		return err
	}

	if _, err := s.conn.Write(payload); err != nil {
		slog.Error("Failed to send request to DAP server", "command", request.Command, "error", err)
		return fmt.Errorf("send %s request: %w", request.Command, err)
	}

	return nil
}
