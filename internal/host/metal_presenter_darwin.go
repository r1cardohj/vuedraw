//go:build darwin

package host

import (
	"runtime"
	"sync"
	"sync/atomic"

	"github.com/ebitengine/purego/objc"
)

type metalPresenter struct {
	layer    objc.ID
	wake     func()
	waiting  *atomic.Bool
	requests chan struct{}
	stop     chan struct{}
	done     chan struct{}
	mu       sync.Mutex
	cond     *sync.Cond
	drawable objc.ID
	fetching bool
	stopping bool
}

func newMetalPresenter(layer objc.ID, wake func(), waiting *atomic.Bool) *metalPresenter {
	presenter := &metalPresenter{
		layer: layer, wake: wake, waiting: waiting, requests: make(chan struct{}, 1),
		stop: make(chan struct{}), done: make(chan struct{}),
	}
	presenter.cond = sync.NewCond(&presenter.mu)
	go presenter.run()
	return presenter
}

func (p *metalPresenter) run() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer close(p.done)
	for {
		select {
		case <-p.requests:
			pool := newAutoreleasePool()
			drawable := p.layer.Send(selector("nextDrawable"))
			if drawable != 0 {
				drawable.Send(selector("retain"))
			}
			pool.Send(selector("drain"))
			p.mu.Lock()
			p.drawable = drawable
			p.fetching = false
			stopping := p.stopping
			p.cond.Broadcast()
			p.mu.Unlock()
			if drawable != 0 && !stopping && p.waiting.Load() && p.wake != nil {
				p.wake()
			}
		case <-p.stop:
			return
		}
	}
}

func (p *metalPresenter) start() {
	p.mu.Lock()
	if p.fetching || p.drawable != 0 || p.stopping {
		p.mu.Unlock()
		return
	}
	p.fetching = true
	p.mu.Unlock()
	p.requests <- struct{}{}
}

func (p *metalPresenter) take() objc.ID {
	p.mu.Lock()
	drawable := p.drawable
	p.drawable = 0
	p.mu.Unlock()
	return drawable
}

func (p *metalPresenter) wait() {
	p.mu.Lock()
	for p.fetching {
		p.cond.Wait()
	}
	p.mu.Unlock()
}

func (p *metalPresenter) prepareLayerChange() {
	p.wait()
	if drawable := p.take(); drawable != 0 {
		drawable.Send(selector("release"))
	}
}

func (p *metalPresenter) close() {
	p.mu.Lock()
	if p.stopping {
		p.mu.Unlock()
		return
	}
	p.stopping = true
	drawable := p.drawable
	p.drawable = 0
	close(p.stop)
	p.mu.Unlock()
	if drawable != 0 {
		drawable.Send(selector("release"))
	}
	<-p.done
}
