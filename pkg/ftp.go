package pkg

type FtpInfo struct {
	Ip       string
	Port     int
	sshPass  string
	UserName string
	Password string
	Folder   string
}

// sh hyahm.sh vsftp update cander 111 /home/ftp/cander
// 从数据库读取配置文件， 增加修改 Accesses 元素来增删改查账号
// 操作完成 将值的更新值改为true
