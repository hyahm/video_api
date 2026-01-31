1. go语言触发异常的场景有哪些？
A. 空指针解析
B. 下标越界
C. 除数为0
D. 调用panic函数



2. 下面的程序的运行结果是（）  

```go
func main() {  
    if (true) {
        defer fmt.Printf("1")
    } else {
        defer fmt.Printf("2")
    }
    fmt.Printf("3")
}
```
A. 321  
B. 32  
C. 31  
D. 13  


3. 对于函数定义：  
```go  
func add(args ...int) int {  
    sum :=0
    for _,arg := range args { 
        sum += arg
    }
    return sum
}
```
 
下面对add函数调用正确的是（）  
A. add(1, 2)   
B. add(1, 3, 7)   
C. add([]int{1, 2})  
D. add([]int{1, 3, 7}...)  


4. 如果让自己的电脑上的服务能让同事访问，假如自己的内网ip是 192.168.1.50   网段: 192.168.1.0/24 那么监听端口可以填哪些
A. localhost:8080  
B. :8080  
C. 192.168.1.200:8000  
D. 0.0.0.0:8080  


5. 下面属于关键字的是（）
A. func
B. def
C. struct
D. class


6. 下面的代码有什么问题， 有没有改进的地方?

```go
type UserAges struct {
	ages map[string]int
	mu   sync.Mutex
}

func (ua *UserAges) Add(name string, age int) {
	ua.mu.Lock()
	defer ua.mu.Unlock()
	ua.ages[name] = age
}

func (ua *UserAges) Get(name string) int {
	if age, ok := ua.ages[name]; ok {
		return age
	}
	return -1
}
```


7. 下面输出什么

```go
func main() {
	a := []int{1, 3, 4}
	b := a[1:]
	for i, v := range b {
		b[i] = v + 10
	}
	
	b = append(b, 50)
	fmt.Println(a)
	fmt.Println(b)
}
```


8. 用一条SQL 语句 查询出每门课都大于80 分的学生姓名  

表： user
id  name
1   张三
2   李四
3   王五

表： score
id uid   kecheng   fenshu  
1	1     语文       81   
2	1     数学       75  
3	1     语文       76  
4	2     数学       90  
5	2     语文       81  
6	3     数学       100  
7	3     英语       90   
 

9. 如果合理设计表用来存储下面的对应关系
name   kecheng   fenshu  
张三     语文       81  
张三     数学       75  
李四     语文       76  
李四     数学       90  
王五     语文       81  
王五     数学       100  
王五     英语       90  




10. 定义一个包内全局字符串变量，下面语法正确的是（）
A. var str string
B. str := ""
C. str = ""
D. var str = ""


机试题：

数据库地址： 192.168.50.250
数据库账号： test
数据库密码： 123456
库名：       test

有一张表   user

```sql
 CREATE TABLE `user` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `username` varchar(30) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '',
  `password` varchar(50) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=8 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci 
```

 编写一个登陆接口
/user/login  
```json
{
    "username": "xxxx",
    "password": "xxxx"
}
```
返回
{
	"code": 0,
	"msg": "success",
	"token": "xxxx"
}
