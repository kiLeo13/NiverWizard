package idgen

import (
	"fmt"
	"github.com/bwmarrin/snowflake"
	"niverwizard/internal/config"
)

type SnowflakeGenerator struct {
	node *snowflake.Node
}

func NewSnowflakeGenerator(cfg config.IDConfig) (*SnowflakeGenerator, error) {
	snowflake.Epoch = cfg.SnowflakeEpoch

	node, err := snowflake.NewNode(cfg.SnowflakeNodeID)
	if err != nil {
		return nil, fmt.Errorf("create snowflake node: %w", err)
	}

	return &SnowflakeGenerator{
		node: node,
	}, nil
}

func (g *SnowflakeGenerator) NewID() ID {
	return ID(g.node.Generate().Int64())
}
