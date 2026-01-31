package model

import (
	"os"
)

// ftp 配置文件结构体
// Access provides rules around any access
type Access struct {
	User          string            `json:"user"`            // User authenticating
	Pass          string            `json:"pass"`            // Password used for authentication
	Fs            string            `json:"fs"`              // Backend used for accessing file
	Params        map[string]string `json:"params"`          // Backend parameters
	Logging       Logging           `json:"logging"`         // Logging parameters
	ReadOnly      bool              `json:"read_only"`       // Read-only access
	Shared        bool              `json:"shared"`          // Shared FS instance
	SyncAndDelete *SyncAndDelete    `json:"sync_and_delete"` // Local empty directory and synchronization
}

// SyncAndDelete provides
type SyncAndDelete struct {
	Enable    bool   `json:"enable"`    // Instant write
	Directory string `json:"directory"` // Directory
}

// PortRange defines a port-range
// ... used only for the passive transfer listening range at this stage.
type PortRange struct {
	Start int `json:"start"` // Start of the range
	End   int `json:"end"`   // End of the range
}

// Logging defines how we will log accesses
type Logging struct {
	FtpExchanges bool `json:"ftp_exchanges"` // Log all ftp exchanges
	FileAccesses bool `json:"file_accesses"` // Log all file accesses
}

// TLS define the TLS Config
type TLS struct {
	ServerCert *ServerCert `json:"server_cert"` // Server certificates
}

// ServerCert defines the TLS server certificate config
type ServerCert struct {
	Cert string `json:"cert"` // Public certificate(s)
	Key  string `json:"key"`  // Private key
}

// Content defines the content of the config file
type Content struct {
	Version                  int        `json:"version"`                     // File format version
	ListenAddress            string     `json:"listen_address"`              // Address to listen on
	PublicHost               string     `json:"public_host"`                 // Public host to listen on
	MaxClients               int        `json:"max_clients"`                 // Maximum clients who can connect
	Accesses                 []*Access  `json:"accesses"`                    // Accesses offered to users
	PassiveTransferPortRange *PortRange `json:"passive_transfer_port_range"` // Listen port range
	Logging                  Logging    `json:"logging"`                     // Logging parameters
	TLS                      *TLS       `json:"tls"`                         // TLS Config
}

type Config struct {
	ID     int64   `json:"id" db:"id,default"`
	Name   string  `json:"name" db:"name"`
	Config Content `json:"config" db:"config"`
	New    bool    `json:"new" db:"new"`
}

func (c *Config) Create(user, pass, path, name string) error {
	err := c.Select(name)
	if err != nil {
		return err
	}
	// 创建目录
	os.MkdirAll(path, 0755)
	ok := c.exsit(user, pass, path)
	if ok {
		// 如果存在就直接修改
		return c.Update(user, pass, path, name)
	}
	// 要判断原来是否存在， 如果存在就只修改
	a := &Access{
		User:   user,
		Pass:   pass,
		Fs:     "os",
		Params: map[string]string{"basePath": path},
	}
	c.Config.Accesses = append(c.Config.Accesses, a)
	c.New = true
	result := DB.UpdateInterface(c, "update config set $set where name=?", name)
	return result.Err
}

func (c *Config) Delete(user, name string) error {
	err := c.Select(name)
	if err != nil {
		return err
	}
	for i, v := range c.Config.Accesses {
		if v.User == user {
			c.Config.Accesses = append(c.Config.Accesses[:i], c.Config.Accesses[i+1:]...)
			c.New = true
			break
		}
	}
	if c.New {
		result := DB.UpdateInterface(c, "update config set $set where name=?", name)
		return result.Err
	}
	return nil
}

func (c *Config) exsit(user, pass, path string) bool {
	for i, v := range c.Config.Accesses {
		if v.User == user {
			if v.Pass != pass || v.Params == nil || v.Params["basePath"] != path {
				c.New = true
				if v.Params == nil {
					c.Config.Accesses[i].Params = make(map[string]string)
				}
				c.Config.Accesses[i].Pass = pass
				c.Config.Accesses[i].Params["basePath"] = path
			}
			return true
		}
	}
	return false
}

func (c *Config) Update(user, pass, path, name string) error {
	err := c.Select(name)
	if err != nil {
		return err
	}
	os.MkdirAll(path, 0755)
	c.exsit(user, pass, path)
	if c.New {
		result := DB.UpdateInterface(c, "update config set $set where name=?", name)
		return result.Err
	}
	return nil

}

func (c *Config) Select(name string) error {
	result := DB.Select(&c, "select * from config where name=?", name)
	return result.Err
}
