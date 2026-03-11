package eth

import (
	"context"
	"time"

	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ranxx/go-server-template/config"
)

var _client *ethclient.Client

// InitClient init eth client
func InitClient(cfg config.Ethereum) (*ethclient.Client, error) {
	if !cfg.Enable {
		return nil, nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	client, err := ethclient.DialContext(ctx, cfg.RPCURL)
	if err != nil {
		return nil, err
	}

	_client = client
	return _client, nil
}

// GetClient get eth client
func GetClient() *ethclient.Client {
	return _client
}
