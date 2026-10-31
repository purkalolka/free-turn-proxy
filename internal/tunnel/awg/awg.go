// Package awg реализует tunnel.Backend поверх amneziawg-go.
package awg

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/amnezia-vpn/amneziawg-go/v3/conn"
	"github.com/amnezia-vpn/amneziawg-go/v3/device"

	"github.com/samosvalishe/free-turn-proxy/internal/logx"
	"github.com/samosvalishe/free-turn-proxy/internal/tunnel"
)

type Deps struct {
	Bind conn.Bind
	Log  logx.Logger
	// Protect исключает сокеты bind из туннеля (VpnService.protect); nil - бэкенд поверх пайпа релея.
	Protect func(fd int) bool
}

type Backend struct {
	deps Deps

	mu  sync.Mutex
	dev *device.Device
}

func New(deps Deps) *Backend {
	deps.Log = logx.OrNop(deps.Log)
	return &Backend{deps: deps}
}

func (b *Backend) Up(cfg *tunnel.Config, tunFD int) error {
	uapi, err := tunnel.UAPI(cfg)
	if err != nil {
		CloseTUNFD(tunFD)
		return err
	}

	b.mu.Lock()
	defer b.mu.Unlock()
	if b.dev != nil {
		CloseTUNFD(tunFD)
		return errors.New("awg: tunnel is already up")
	}

	tunDev, err := openTUN(tunFD)
	if err != nil {
		return err
	}
	if BlockQUIC.Load() {
		tunDev = &quicFilter{Device: tunDev}
	}
}
