package committer

import (
	"context"

	"cloud.google.com/go/spanner"
)

type Plan struct {
	mutations []*spanner.Mutation
}

func NewPlan() *Plan {
	return &Plan{}
}

func (p *Plan) Add(m *spanner.Mutation) {
	if m != nil {
		p.mutations = append(p.mutations, m)
	}
}

func (p *Plan) Mutations() []*spanner.Mutation {
	return p.mutations
}

type Committer struct {
	client *spanner.Client
}

func NewCommitter(client *spanner.Client) *Committer {
	return &Committer{client: client}
}

func (c *Committer) Apply(ctx context.Context, plan *Plan) error {
	if len(plan.mutations) == 0 {
		return nil
	}
	_, err := c.client.Apply(ctx, plan.mutations)
	return err
}
