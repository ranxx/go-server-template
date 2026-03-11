package eth

import (
	"context"
	"math/big"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/go-redis/redis/v8"
	"github.com/ranxx/go-server-template/internal/db"
	"github.com/ranxx/go-server-template/internal/tasker"
	"github.com/ranxx/go-server-template/pkg/log"
)

// ERC20TransferEvent Represents a generic ERC20 Transfer event
type ERC20TransferEvent struct {
	Token common.Address
	From  common.Address
	To    common.Address
	Value *big.Int
	Raw   types.Log
}

// ERC20WatchOptions Configuration for the generic ERC20 watcher
type ERC20WatchOptions struct {
	Addresses       []common.Address
	TransferHandler func(ctx context.Context, event *ERC20TransferEvent)
	RedisKey        string // Unique key for storing the last processed block
	StartBlock      uint64
	BatchSize       uint64
	Interval        string // e.g., "@every 5s"
}

// ERC20Watcher Generic watcher for ERC20 Transfer events
type ERC20Watcher struct {
	opts  *ERC20WatchOptions
	block uint64
}

// TransferEventSignature The standard ERC20 Transfer event signature (keccak256("Transfer(address,address,uint256)"))
var TransferEventSignature = common.HexToHash("0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef")

// NewERC20Watcher Creates a new generic ERC20 watcher
func NewERC20Watcher(opts *ERC20WatchOptions) *ERC20Watcher {
	if opts.BatchSize == 0 {
		opts.BatchSize = 100
	}
	if opts.Interval == "" {
		opts.Interval = "@every 5s"
	}
	return &ERC20Watcher{
		opts: opts,
	}
}

// Start Starts the watcher
func (w *ERC20Watcher) Start() error {
	ctx := context.Background()

	// Try to get last processed block from Redis
	if w.opts.RedisKey != "" {
		currentBlock, err := db.Redis().Get(ctx, w.opts.RedisKey).Uint64()
		if err == nil {
			w.block = currentBlock
		} else if err != redis.Nil {
			log.Logrus().Errorf("Failed to get last block for %s: %v", w.opts.RedisKey, err)
		}
	}

	// If no block found in redis, use StartBlock or Current Block
	if w.block == 0 {
		if w.opts.StartBlock > 0 {
			w.block = w.opts.StartBlock
		} else {
			latest, err := GetClient().BlockNumber(ctx)
			if err != nil {
				return err
			}
			w.block = latest
		}
	}

	tasker.Get().AddJob(w.opts.Interval, w)
	log.Logrus().Infof("ERC20 Watcher started at block %d for %d addresses", w.block, len(w.opts.Addresses))
	return nil
}

// Run Process blocks
func (w *ERC20Watcher) Run() {
	ctx := context.TODO()
	latestBlock, err := GetClient().BlockNumber(ctx)
	if err != nil {
		log.Logrus().Errorf("Failed to get latest block: %v", err)
		return
	}

	if latestBlock <= w.block {
		return
	}

	endBlock := latestBlock
	if endBlock-w.block > w.opts.BatchSize {
		endBlock = w.block + w.opts.BatchSize
	}

	query := ethereum.FilterQuery{
		FromBlock: big.NewInt(int64(w.block + 1)),
		ToBlock:   big.NewInt(int64(endBlock)),
		Addresses: w.opts.Addresses,
		Topics: [][]common.Hash{
			{TransferEventSignature},
		},
	}

	logs, err := GetClient().FilterLogs(ctx, query)
	if err != nil {
		log.Logrus().Errorf("Failed to filter logs: %v", err)
		return
	}

	for _, vLog := range logs {
		// Standard ERC20 Transfer has 3 topics: Signature, From, To
		// And Value in Data
		if len(vLog.Topics) < 3 {
			continue
		}

		event := &ERC20TransferEvent{
			Token: vLog.Address,
			From:  common.BytesToAddress(vLog.Topics[1].Bytes()),
			To:    common.BytesToAddress(vLog.Topics[2].Bytes()),
			Value: new(big.Int).SetBytes(vLog.Data),
			Raw:   vLog,
		}

		if w.opts.TransferHandler != nil {
			w.opts.TransferHandler(ctx, event)
		}
	}

	w.block = endBlock
	if w.opts.RedisKey != "" {
		db.Redis().Set(ctx, w.opts.RedisKey, w.block, 0)
	}
}
