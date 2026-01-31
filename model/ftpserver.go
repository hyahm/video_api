package model

import (
	"bytes"
	"fmt"
	"io/ioutil"
	"os/user"
	"path/filepath"
	"strings"

	"github.com/hyahm/golog"
	"golang.org/x/crypto/ssh"
)

type FtpServer struct {
	ID         int64  `json:"id" db:"id,default"`
	Name       string `json:"name"  db:"name"`
	Ip         string `json:"ip" db:"ip"`
	Folder     string `json:"folder" db:"folder"`
	CreateTime int64  `json:"create_time" db:"create_time"`
	UpdateTime int64  `json:"update_time" db:"update_time"`
	SshPort    int    `json:"ssh_port" db:"ssh_port"`
}

func GetAllFtps() ([]*FtpServer, error) {
	ftps := make([]*FtpServer, 0)
	result := DB.Select(&ftps, "select * from ftp_server")
	return ftps, result.Err
}

func (ftp *FtpServer) GetFtpById(id interface{}) error {
	result := DB.Select(&ftp, "select * from ftp_server where id=?", id)
	return result.Err
}

func DeleteFtp(id interface{}) error {
	result := DB.Delete("delete from ftp_server where id=?", id)
	return result.Err
}

func (ftp *FtpServer) Save() error {
	if ftp.ID > 0 {
		result := DB.UpdateInterface(ftp, "update ftp_server set $set where id=?", ftp.ID)
		return result.Err
	} else {
		result := DB.InsertInterfaceWithID(ftp, "insert into ftp_server($key) values($value)")
		if result.Err != nil {
			return result.Err
		}
		ftp.ID = result.LastInsertId
		return nil
	}

}

func (fi *FtpServer) connssh(cmd string) error {
	golog.Info(cmd)
	homeDir, err := user.Current()
	if err != nil {
		golog.Error(err)
		return err
	}
	key, err := ioutil.ReadFile(filepath.Join(homeDir.HomeDir, ".ssh", "id_rsa"))
	if err != nil {
		golog.Error(err)
		return fmt.Errorf("unable to read private key: %v", err)
	}
	key = bytes.ReplaceAll(key, []byte("\r"), []byte{})
	// Create the Signer for this private key.
	signer, err := ssh.ParsePrivateKey(key)
	if err != nil {
		golog.Error(err)
		return fmt.Errorf("unable to parse private key: %v", err)
	}
	config := &ssh.ClientConfig{
		User: "root",
		Auth: []ssh.AuthMethod{
			// Use the PublicKeys method for remote authentication.
			ssh.PublicKeys(signer),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
	}
	golog.Info(fi.Ip, fi.SshPort)
	client, err := ssh.Dial("tcp", fmt.Sprintf("%s:%d", fi.Ip, fi.SshPort), config)

	if err != nil {
		golog.Error(err)
		return err
	}
	session, err := client.NewSession()
	if err != nil {
		golog.Error(err)
		return err
	}
	b, err := session.CombinedOutput(cmd)
	// err = session.Run(cmd)
	golog.Error(err)
	golog.Error(string(b))
	return err

}

func (fi *FtpServer) AddVsftpUser(user, password string) error {
	root := filepath.Join(fi.Folder, user)
	// 支持windows服务器
	root = strings.ReplaceAll(root, "\\", "/")
	cmd := fmt.Sprintf("sh hyahm.sh vsftp add %s %s %s", user, password, root)
	return fi.connssh(cmd)
}

func (fi *FtpServer) DelVsftpUser(user string) error {
	cmd := fmt.Sprintf("sh hyahm.sh vsftp delete %s", user)
	return fi.connssh(cmd)
}

func (fi *FtpServer) UpdateVsftpUser(user, password string) error {
	root := filepath.Join(fi.Folder, user)
	root = strings.ReplaceAll(root, "\\", "/")
	cmd := fmt.Sprintf("sh hyahm.sh vsftp update %s %s %s", user, password, root)
	return fi.connssh(cmd)
}

func (fi *FtpServer) AddPureUser(user, password string) error {
	root := filepath.Join(fi.Folder, user)
	// 支持windows服务器
	root = strings.ReplaceAll(root, "\\", "/")
	cmd := fmt.Sprintf("sh hyahm.sh vsftp add %s %s %s", user, password, root)

	return fi.connssh(cmd)
}

func (fi *FtpServer) DelPureUser(user string) error {
	cmd := fmt.Sprintf("sh hyahm.sh vsftp delete %s", user)
	return fi.connssh(cmd)
}

func (fi *FtpServer) UpdatePureUser(user, password string) error {
	root := filepath.Join(fi.Folder, user)
	root = strings.ReplaceAll(root, "\\", "/")
	cmd := fmt.Sprintf("sh hyahm.sh vsftp update %s %s %s", user, password, root)
	return fi.connssh(cmd)
}

func (fi *FtpServer) AddFtpUser(user, password string) error {
	root := filepath.Join(fi.Folder, user)
	// 支持windows服务器
	root = strings.ReplaceAll(root, "\\", "/")
	config := &Config{}
	return config.Create(user, password, root, "ftpserver")
}

func (fi *FtpServer) DelFtpUser(user string) error {
	config := &Config{}
	return config.Delete(user, "ftpserver")
}

func (fi *FtpServer) UpdateFtpUser(user, password string) error {
	root := filepath.Join(fi.Folder, user)
	root = strings.ReplaceAll(root, "\\", "/")
	config := &Config{}
	return config.Update(user, password, root, "ftpserver")
}
