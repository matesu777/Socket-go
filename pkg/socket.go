package pkg

import (
	"net"
	"os"
	"syscall"
)

type NetSocket struct {
	Fd int
}

func (ns *NetSocket) Read(p []byte) (int, error) {
    if len(p) == 0 {
        return 0, nil
    }
    n, err := syscall.Read(ns.Fd, p)
    if err != nil {
        n = 0
    }
    return n, err
}
func (ns *NetSocket) Write(p []byte) (int, error) {
    n, err := syscall.Write(ns.Fd, p)
    if err != nil {
        n = 0
    }
    return n, err
}
func (ns *NetSocket) Accept() (*NetSocket, error) {
    nFd, _, err := syscall.Accept(ns.Fd)
    if err == nil {
        syscall.CloseOnExec(nFd)
    }
    if err != nil {
        return nil, err
    }
    return &NetSocket{nFd}, nil
}
func (ns *NetSocket) Close() error {
    return syscall.Close(ns.Fd)
}


func NewNetSocket(ip net.IP, port int) (*NetSocket, error) {
	syscall.ForkLock.Lock()

    Fd, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_STREAM, 0)
    if err != nil {
        return nil, os.NewSyscallError("socket", err)
    }
    syscall.ForkLock.Unlock()

    if err = syscall.SetsockoptInt(Fd, syscall.SOL_SOCKET, syscall.SO_REUSEADDR, 1); err != nil {
        syscall.Close(Fd)
        return nil, os.NewSyscallError("setsockopt", err)
    }

    sa := &syscall.SockaddrInet4{Port: port}
    copy(sa.Addr[:], ip)
    if err = syscall.Bind(Fd, sa); err != nil {
        return nil, os.NewSyscallError("bind", err)
    }

    if err = syscall.Listen(Fd, syscall.SOMAXCONN); err != nil {
        return nil, os.NewSyscallError("listen", err)
    }
    return &NetSocket{Fd: Fd}, nil
}
