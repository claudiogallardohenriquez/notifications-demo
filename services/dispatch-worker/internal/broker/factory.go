package broker

import (
	"fmt"
	"os"
	"time"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill-googlecloud/pkg/googlecloud"
	"github.com/ThreeDotsLabs/watermill-redisstream/pkg/redisstream"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/redis/go-redis/v9"
)

type Factory struct {
	Driver    string
	RedisAddr string
	ProjectID string
}

func FromEnv() Factory {
	return Factory{Driver: env("BROKER_DRIVER", "redis"), RedisAddr: env("REDIS_ADDR", "localhost:6379"), ProjectID: env("GOOGLE_CLOUD_PROJECT", "notifications-local")}
}

func (f Factory) Publisher() (message.Publisher, error) {
	switch f.Driver {
	case "redis":
		client := redis.NewClient(&redis.Options{Addr: f.RedisAddr, Password: os.Getenv("REDIS_PASSWORD")})
		pub, err := redisstream.NewPublisher(redisstream.PublisherConfig{Client: client}, watermill.NopLogger{})
		if err != nil {
			client.Close()
		}
		return pub, err
	case "pubsub":
		return googlecloud.NewPublisher(googlecloud.PublisherConfig{ProjectID: f.ProjectID}, watermill.NopLogger{})
	default:
		return nil, fmt.Errorf("unsupported broker driver %q", f.Driver)
	}
}

func (f Factory) Subscriber() (message.Subscriber, error) {
	switch f.Driver {
	case "redis":
		client := redis.NewClient(&redis.Options{Addr: f.RedisAddr, Password: os.Getenv("REDIS_PASSWORD")})
		sub, err := redisstream.NewSubscriber(redisstream.SubscriberConfig{
			Client: client, ConsumerGroup: "dispatch-worker", OldestId: "0",
			BlockTime: time.Second, DisableIndefiniteInitialBlock: true,
		}, watermill.NopLogger{})
		if err != nil {
			client.Close()
		}
		return sub, err
	case "pubsub":
		return googlecloud.NewSubscriber(googlecloud.SubscriberConfig{ProjectID: f.ProjectID}, watermill.NopLogger{})
	default:
		return nil, fmt.Errorf("unsupported broker driver %q", f.Driver)
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
