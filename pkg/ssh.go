package pkg

import (
	"errors"
	"fmt"
	"io"
	"io/ioutil"
	"os"
	"os/user"
	"path/filepath"
	"strings"
	"time"

	"github.com/hyahm/golog"
	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

var (
	DefaultSShTcpTimeout = 15 * time.Second // 与ssh建立连接的默认时间，自己设置一个就行
)

// 错误定义
var (
	InvalidHostName = errors.New("invalid parameters: hostname is empty")
	InvalidPort     = errors.New("invalid parameters: port must be range 0 ~ 65535")
)

// 返回当前用户名
func getCurrentUser() string {
	user, _ := user.Current()
	return user.Username
}

// 存放执行结果的结构体信息
type ExecInfo struct {
	Cmd      string
	Output   []byte
	ExitCode int
}

func (e *ExecInfo) OutputString() string {
	return string(e.Output)
}

func (e *ExecInfo) String() string {
	return fmt.Sprintf(`ExecInfo(cmd: "%s", exitcode: %d)`,
		e.Cmd, e.ExitCode)
}

type AuthConfig struct {
	*ssh.ClientConfig
	User     string
	Password string
	KeyFile  string
	Timeout  time.Duration
}

func (a *AuthConfig) setDefault() {
	if a.User == "" {
		a.User = getCurrentUser()
	}

	if a.KeyFile == "" {
		userHome, _ := os.UserHomeDir()
		a.KeyFile = fmt.Sprintf("%s/.ssh/id_rsa", userHome)
	}

	if a.Timeout == 0 {
		a.Timeout = DefaultSShTcpTimeout
	}
}

func (a *AuthConfig) SetAuthMethod() (ssh.AuthMethod, error) {
	a.setDefault()
	if a.Password != "" {
		return ssh.Password(a.Password), nil
	}
	data, err := ioutil.ReadFile(a.KeyFile)
	if err != nil {
		return nil, err
	}
	singer, err := ssh.ParsePrivateKey(data)
	if err != nil {
		return nil, err
	}
	return ssh.PublicKeys(singer), nil
}

func (a *AuthConfig) ApplyConfig() error {
	authMethod, err := a.SetAuthMethod()
	if err != nil {
		return err
	}
	a.ClientConfig = &ssh.ClientConfig{
		User:            a.User,
		Auth:            []ssh.AuthMethod{authMethod},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         a.Timeout,
	}
	return nil
}

// 存放连接的结构体
type conn struct {
	client     *ssh.Client
	sftpClient *sftp.Client
}

func (c *conn) Close() {
	if c.sftpClient != nil {
		c.sftpClient.Close()
		c.sftpClient = nil
	}
	if c.client != nil {
		c.client.Close()
		c.client = nil
	}
}

// SSHClient结构体
type SSHClient struct {
	conn
	HostName   string
	Port       int
	AuthConfig AuthConfig
}

// 设置默认端口信息
func (s *SSHClient) setDefaultValue() {
	if s.Port == 0 {
		s.Port = 22
	}
}

// 与远程主机连接
func (s *SSHClient) Connect() error {
	if s.client != nil {
		return nil
	}
	if err := s.AuthConfig.ApplyConfig(); err != nil {
		return err
	}
	s.setDefaultValue()
	addr := fmt.Sprintf("%s:%d", s.HostName, s.Port)
	var err error
	s.client, err = ssh.Dial("tcp", addr, s.AuthConfig.ClientConfig)
	if err != nil {
		return err
	}
	return nil
}

// 一个session只能执行一次命令，也就是说不能在同一个session执行多次s.session.CombinedOutput
// 如果想执行多次，需要每条为每个命令创建一个session(这里是这样做)
func (s *SSHClient) Exec(cmd string) (*ExecInfo, error) {
	session, err := s.client.NewSession()
	if err != nil {
		return nil, err
	}
	defer session.Close()
	output, err := session.CombinedOutput(cmd)
	var exitcode int
	if err != nil {
		// 断言转成具体实现类型，获取返回值
		exitcode = err.(*ssh.ExitError).ExitStatus()
	}
	return &ExecInfo{
		Cmd:      cmd,
		Output:   output,
		ExitCode: exitcode,
	}, nil
}

func (s *SSHClient) upload(localPath string, dstPath string) error {

	localFileObj, err := os.Open(localPath)
	if err != nil {
		golog.Error(err)
		return err
	}
	defer localFileObj.Close()

	dstFileObj, err := s.sftpClient.Create(dstPath)
	if err != nil {
		golog.Error(err)
		return err
	}
	defer dstFileObj.Close()

	io.Copy(dstFileObj, localFileObj)

	return nil
}

// 将本地文件上传到远程主机上
func (s *SSHClient) Upload(localPath string, dstPath string) error {
	// 判断本地的路径是文件还是目录
	fs, err := os.Stat(localPath)
	if err != nil {
		golog.Error(err)
		return err
	}
	if !fs.IsDir() {
		return s.upload(localPath, dstPath)
	} else {
		return s.splitDir(localPath, dstPath)
	}

}

func (s *SSHClient) splitDir(localPath string, dstPath string) error {
	var err error
	// 如果sftp客户端没有打开，就打开，为了复用
	if s.sftpClient == nil {
		if s.sftpClient, err = sftp.NewClient(s.client); err != nil {
			return err
		}
	}
	fdes, err := os.ReadDir(localPath)
	if err != nil {
		golog.Error(err)
		return err
	}
	err = s.sftpClient.MkdirAll(dstPath)
	if err != nil {
		golog.Error(err)
		return err
	}
	for _, fi := range fdes {
		localName := filepath.Join(localPath, fi.Name())
		remoteName := filepath.Join(dstPath, fi.Name())
		remoteName = strings.ReplaceAll(remoteName, "\\", "/")
		if fi.IsDir() {
			// 创建远程目录
			s.splitDir(localName, remoteName)
		} else {
			s.upload(localName, remoteName)
		}
	}
	return nil
}

// 从远程主机上下载文件到本地
func (s *SSHClient) download(dstPath string, localPath string) error {
	var err error
	if s.sftpClient == nil {
		if s.sftpClient, err = sftp.NewClient(s.client); err != nil {
			return err
		}
	}
	//defer s.sftpClient.Close()
	localFileObj, err := os.Create(localPath)
	if err != nil {
		return err
	}
	defer localFileObj.Close()

	dstFileObj, err := s.sftpClient.Open(dstPath)
	if err != nil {
		return err
	}
	defer dstFileObj.Close()

	io.Copy(localFileObj, dstFileObj)
	if err != nil {
		return err
	}
	return nil
}

// 从远程主机上下载文件到本地
func (s *SSHClient) Download(dstPath string, localPath string) error {
	var err error
	// 如果sftp客户端没有打开，就打开，为了复用
	if s.sftpClient == nil {
		if s.sftpClient, err = sftp.NewClient(s.client); err != nil {
			return err
		}
	}
	// 判断本地的路径是文件还是目录
	fs, err := s.sftpClient.Stat(dstPath)
	if err != nil {
		golog.Error(err)
		return err
	}
	if !fs.IsDir() {
		return s.download(dstPath, localPath)
	} else {
		return s.splitDird(dstPath, localPath)
	}
}

func (s *SSHClient) splitDird(dstPath, localPath string) error {

	fdes, err := s.sftpClient.ReadDir(dstPath)
	if err != nil {
		golog.Error(err)
		return err
	}
	err = os.MkdirAll(localPath, 0755)
	if err != nil {
		golog.Error(err)
		return err
	}
	for _, fi := range fdes {
		localName := filepath.Join(localPath, fi.Name())
		remoteName := filepath.Join(dstPath, fi.Name())
		remoteName = strings.ReplaceAll(remoteName, "\\", "/")
		if fi.IsDir() {
			// 创建远程目录
			s.splitDird(remoteName, localName)
		} else {
			s.download(remoteName, localName)
		}
	}
	return nil
}

// SSHclient的构造方法
func NewSSHClient(hostname string, port int, authConfig AuthConfig) (*SSHClient, error) {
	switch {
	case hostname == "":
		return nil, InvalidHostName
	case port > 65535 || port < 0:
		return nil, InvalidPort
	}
	sshClient := &SSHClient{HostName: hostname, Port: port, AuthConfig: authConfig}
	err := sshClient.Connect()
	if err != nil {
		return nil, err
	}
	return sshClient, nil
}

// func main() {
// 	defer golog.Sync()
// 	// 测试
// 	sshClient, err := NewSSHClient("139.155.179.83", 22, AuthConfig{User: "root"})
// 	if err != nil {
// 		fmt.Println(err)
// 		return
// 	}
// 	defer sshClient.Close()
// 	//第一次 执行命令
// 	execinfo, err := sshClient.Exec("ls -l")
// 	fmt.Println(execinfo.OutputString(), err)
// 	//第二次执行命令
// 	out1, exitcode2 := sshClient.Exec("ifconfig -a")
// 	fmt.Println(out1.String(), exitcode2)
// 	// 上传文件
// 	// err = sshClient.Upload("D:\\nginx-1.19.9", "/root/nginx")
// 	// fmt.Println(transInfoUpload, err)
// 	// 下载文件
// 	err = sshClient.Download("/root/nginx", "nginx")
// 	golog.Info(err)
// 	// fmt.Println(transInfoDownload, err)
// }
