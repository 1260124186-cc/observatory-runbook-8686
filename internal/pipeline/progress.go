package pipeline

import (
	"fmt"
	"sync/atomic"
)

type Progress struct {
	total     int
	completed atomic.Int64
	workers   atomic.Int64
}

func NewProgress(total int) *Progress { return &Progress{total: total} }
func (p *Progress) SetWorkers(n int)  { p.workers.Store(int64(n)) }
func (p *Progress) WorkerCount() int  { return int(p.workers.Load()) }
func (p *Progress) Mark()             { p.completed.Add(1) }
func (p *Progress) Done() bool        { return int(p.completed.Load()) >= p.total }
func (p *Progress) String() string    { return fmt.Sprintf("%d/%d", p.completed.Load(), p.total) }
