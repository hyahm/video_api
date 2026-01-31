package queue

import (
	"github.com/hyahm/goconfig"
	"github.com/hyahm/xredis"
	// redigo "github.com/gomodule/redigo/redis"
)

var rconn *xredis.GoRedis

func InitQueue() {

	conf := xredis.Options{
		// Addr:     goconfig.ReadString("redis.addr", "23.225.165.34:6379"),
		Addr: goconfig.ReadString("redis.addr", "192.168.50.250:6379"),
		// Password: goconfig.ReadPassword("redis.pass", "hugonodahaiten"),
		Password: goconfig.ReadPassword("redis.pass", ""),
		DB:       10,
		PoolSize: 2,
	}
	var err error
	rconn, err = xredis.Conn(conf)
	if err != nil {
		panic(err)
	}

}

// func InitQueue() {

// 	redis_host := "127.0.0.1"
//     redis_port := 6379
//     pool_size := 20
//     pool = redigo.NewPool(func() (redigo.Conn, error) {
//         c, err := redigo.Dial("tcp", fmt.Sprintf("%s:%d", redis_host, redis_port))
//         if err != nil {
//             return nil, err
//         }
//         return c, nil
// 	}
// }
