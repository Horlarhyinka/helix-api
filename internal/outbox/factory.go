package outbox

import (
	"context"
	"encoding/json"
	"fmt"
	"golang.org/x/sync/errgroup"
	iOutbox "helix-api/internal/interfaces/outbox"
	iRepos "helix-api/internal/interfaces/repositories"
	"helix-api/internal/models"
	"time"

	"github.com/sirupsen/logrus"
)

type OutboxFactory struct {
	repo      iRepos.OutboxRepository
	providers map[string]iOutbox.OutboxProvider
	log       *logrus.Entry
}

const (
	poolSize         = 8
	priorityPoolSize = 4
	drainCap         = 100
)

func NewOutboxFactory(repo iRepos.OutboxRepository, log *logrus.Entry) iOutbox.OutboxFactory {
	return &OutboxFactory{
		repo:      repo,
		providers: make(map[string]iOutbox.OutboxProvider),
		log:       log,
	}
}

func (o *OutboxFactory) Register(p iOutbox.OutboxProvider) error {
	if p == nil || p.GetName() == "" {
		return iOutbox.ErrInvalidOrNilProvider
	}
	if _, ok := o.providers[p.GetName()]; ok {
		return fmt.Errorf("provider %s already registered", p.GetName())
	}
	o.providers[p.GetName()] = p
	return nil
}

func (o *OutboxFactory) GetProvider(name string) iOutbox.OutboxProvider {
	p, ok := o.providers[name]
	if !ok {
		return nil
	}
	return p
}

func (o *OutboxFactory) Enqueue(ctx context.Context, handler string, identifier string, data any) error {
	dataBytes, err := json.Marshal(data)
	if err != nil {
		return err
	}
	outbox := models.Outbox{
		Identifier: identifier,
		Handler:    handler,
		Data:       string(dataBytes),
	}
	if _, err := o.repo.CreateOutbox(ctx, outbox); err != nil {
		return err
	}
	return nil
}

func (o *OutboxFactory) PriorityQueue(ctx context.Context, handler string, identifier string, data any) error {
	dataBytes, err := json.Marshal(data)
	if err != nil {
		return err
	}
	outbox := models.Outbox{
		Identifier: identifier,
		Handler:    handler,
		Data:       string(dataBytes),
		Prioritize: true,
	}
	if _, err := o.repo.CreateOutbox(ctx, outbox); err != nil {
		return err
	}
	return nil
}

func (o *OutboxFactory) processJob(ctx context.Context, job *models.Outbox, provider iOutbox.OutboxProvider) error {
	err := provider.Process(job)
	if err == nil {
		if err := o.repo.DeleteByID(ctx, job.ID.String()); err != nil {
			return err
		}
		return nil
	}
	job.FailedCount++
	msg := err.Error()
	job.LastError = &msg
	errTime := time.Now()
	job.LastProcessedAt = &errTime
	job.Status = models.OutboxStatusFailed
	if _, err := o.repo.UpdateOutbox(ctx, *job); err != nil {
		return err
	}
	return err
}

func (o *OutboxFactory) drain(ctx context.Context, handler string, status string) error {
	p := o.GetProvider(handler)
	if p == nil {
		return iOutbox.ErrProviderNotRegistered
	}
	filt := iRepos.ListOutboxFilter{}
	filt.OrderBy = "created_at"
	filt.OrderDir = "desc"
	if status != "" {
		filt.Status = &status
	}
	jobs, _, err := o.repo.ListOutbox(ctx, &filt, &iRepos.ListOutboxOption{})
	if err != nil {
		return err
	}
	eg, egCtx := errgroup.WithContext(ctx)
	eg.SetLimit(poolSize)
	for _, j := range jobs {
		eg.Go(func() error {
			return o.processJob(egCtx, j, p)
		})
	}
	return nil
}

func (o *OutboxFactory) Run(ctx context.Context, intrvlSec int64) <-chan error {
	res := make(chan error)
	ticker := time.NewTicker(time.Second * time.Duration(intrvlSec))
	defer ticker.Stop()
loop:
	for {
		select {
		case <-ticker.C:
			for n, p := range o.providers {
				if p == nil {
					o.log.Warnf("%s provider is nil, skipping outbox drain", n)
					continue
				}
				if err := o.drain(ctx, p.GetName(), models.OutboxStatusQueued); err != nil {
					res <- err
					break loop
				}
				if err := o.drain(ctx, p.GetName(), models.OutboxStatusFailed); err != nil {
					res <- err
					break loop
				}
			}
		case <-ctx.Done():
			return res
		default:
		}
	}
	return res
}
