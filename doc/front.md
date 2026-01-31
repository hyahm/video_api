# 凯撒前端接口

> 与前端交互的接口都是jwt认证
> 返回码code    0： 成功   -1： token过期  1: 其他错误

##  主页相关
### 获取视频列表 /get/home/list

`POST`

> header
-  Content-Type: application/json

> data

|  字段名   | 类型  | 说明 |
|  ----  | ----  |  ----  | 
| english  | string | 分类的英文名 |
| page  | int |  页数 |
| limit  | int |  每页多少条 |

> 请求示例:
```
{
    "english": "dianying",
    "start": 1,
    "limit": 10
}
```
> 返回示例(code: 0表示成功 ， 其他的都是失败)

```
{
   {
    "list": [
        {
            "id": 1,
            "cover": "http://192.168.50.250:8000/temp_source/dm_613005_1/1/dm_613005_1.jpg",
            "title": "xxxxx",
            "count": 10
        }
    ],
    "code": 0,
    "page": 1,
    "total": 1,
    "msg": ""
}
}
```