# 凯撒接口

> 与前端交互的接口都是jwt认证
> 返回码code    0： 成功   -1： token过期  1: 其他错误

##  用户相关
### 用户登录 /user/login
`POST`

> header
-  Content-Type: application/json

> data

|  字段名   | 类型  | 说明 |
|  ----  | ----  |  ----  | 
| username  | string | 用户名 |
| password  | string |  密码 |

> 请求示例:
```
{
    "username": "aaaa",
    "password": "bbbb"
}
```
> 返回示例(code: 0表示成功 ， 其他的都是失败)

```
{
    "code": 0,
    "token": "jwt token"
    "msg": "error message"
}
```


## 大分类相关
###  获取大分类 /category/list  
`POST`

> header
-  Content-Type: application/json
-  Authorization: "Bearer \<jwt token\>"

> data

 **无**


> 返回示例(code: 0表示成功 ， 其他的都是失败)

```
{
    "code": 0,
    "msg": "error message",
    "categorylist": [
        "id": 1,
        "english": "aaaa"
        "name": "测试"
    ]
}
```
###  添加或修改大分类 /category/add  
`POST`

> header
-  Content-Type: application/json
-  Authorization: "Bearer \<jwt token\>"

> data
**id>0就是修改， <=0 就是新增**
```
{
    "id": 1,
    "english": "aaaa"
    "name": "测试"
}
```


> 返回示例(code: 0表示成功 ， 其他的都是失败)

```
{
    "code": 0,
    "msg": "error message"
}
```

###  删除大分类 /category/delete/{id}  
`POST`

> header
-  Content-Type: application/json
-  Authorization: "Bearer \<jwt token\>"

> data

 **无**


> 返回示例(code: 0表示成功 ， 其他的都是失败)

```
{
    "code": 0,
    "msg": "error message"
}
```

###  获取大分类和小分类 /category/subcategory/list
`POST`

> header
-  Content-Type: application/json
-  Authorization: "Bearer \<jwt token\>"

> data

 **无**


> 返回示例(code: 0表示成功 ， 其他的都是失败)

```
{
    "categorylist": [
        {
            "id": 1,
            "english": "dianying",
            "name": "电影",
            "subcategorylist": [
                {
                    "id": 134,
                    "name": "test1"
                },
                {
                    "id": 135,
                    "name": "test2"
                }
            ]
        }
    ],
    "code": 0
}
```

## 小分类接口
###   获取小分类 /subcategory/list/{cid}     
- cid: 大分类id   int类型

`POST`

> header
-  Content-Type: "application/json"
-  Authorization: "Bearer \<jwt token\>"


> data

**无**

> 返回示例(code: 0表示成功 ， 其他的都是失败)

```
{
    "code": 0,
    "msg": "error message",
    "subcategorylist": [
        "id": 1,
        "name": "测试"
    ]
}
```


### 更新小分类的值 /subcategory/update/{int:cid}
- cid: 大分类id   int类型

`POST`

> header
-  Content-Type: "application/json"
-  Authorization: "Bearer \<jwt token\>"
> data

```
[
   {
        "id", 1,
        "name": "test3"
   } ,
    {
        "id", 2,
        "name": "test4"
   } 
    
]
```

> 返回示例(code: 0表示成功 ， 其他的都是失败)

```
{
    "subcategorys": [
        {
            "id": 134,
            "name": "test1",
            "category_id": 1
        },
        {
            "id": 135,
            "name": "test2",
            "category_id": 1
        }
    ],
    "code": 0,
    "msg": ""
}
```

### 添加小分类的值 /subcategory/add/{int:cid}
- cid: 大分类id   int类型

`POST`

> header
-  Content-Type: "application/json"
-  Authorization: "Bearer \<jwt token\>"


> data

```
# 小分类名称
["test1", "test2"]
```

> 返回示例(code: 0表示成功 ， 其他的都是失败)

```
{
    "subcategorys": [
        {
            "id": 134,
            "name": "test1",
            "category_id": 1
        },
        {
            "id": 135,
            "name": "test2",
            "category_id": 1
        }
    ],
    "code": 0,
    "msg": ""
}
```


### 删除小分类 /subcategory/delete

`POST`

> header
-  Content-Type: "application/json"
-  Authorization: "Bearer \<jwt token\>"


> data

```
# 小分类的id
[1, 2, 3]
```

> 返回示例(code: 0表示成功 ， 其他的都是失败)

```
{
    "code": 0,
    "msg": ""
}
```


## 服务器信息
### 获取服务器信息 /serverinfo/get

`POST`

> header
-  Content-Type: "application/json"


> data

`无`

> 返回示例(code: 0表示成功 ， 其他的都是失败)

```
{
    "serverinfo": {
        "id": 1,
        "max_size": 0,
        "resource_ip": "",
        "source_path": "",
        "source_domain": "",
        "cut_path": "",
        "cut_ip": ""
    },
    "msg": "",
    "code": 0
}
```


### 保存服务器信息 /serverinfo/save

`POST`

> header
-  Content-Type: "application/json"
-  Authorization: "Bearer \<jwt token\>"


> data

```
{
    "serverinfo": {
        "id": 1,
        "max_size": 0,
        "resource_ip": "",
        "source_path": "",
        "source_domain": "",
        "cut_path": "",
        "cut_ip": ""
    },
    "msg": "",
    "code": 0
}
```

> 返回示例(code: 0表示成功 ， 其他的都是失败)

```
{
    "msg": "",
    "code": 0
}
```