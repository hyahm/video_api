# 切片的接口


##   判断分类是否存在 /category/isexsit  
`POST`

> header
-  Content-Type: "application/json"

> data

```
{
    "category": "catename",
    "subcategory": "subcat"
}
```

> 返回示例(code: 0表示成功 ， 其他的都是失败)

```
{
    "code": 0,
    "msg": "error message"
}
```



##   判断分类是否存在 /video/save
`POST`

> header
-  Content-Type: "application/json"

> data

```
{
	"identifier": "dm_613005_1",
	"user": "test",
	"rulename": "",
	"video": {
		"title": "大奶网红曼曼和炮友玩SM滴蜡那性感的馒头小逼手指摸几下就出水",
		"keywords": "",
		"source": "",
		"comment": "",
		"description": "",
		"tags": "",
		"year": 2021,
		"director": "",
		"douban": 0.0,
		"imdb": 0.0,
		"area": "",
		"num": 1,
		"subtitle": "",
		"program": "",
		"subcategory": "动画,喜剧",
		"category": "电影",
		"actor": "",
        "count": 1,
	},
	"postparam": {
		"duration": 0,
		"play_url": "",
		"download_url": "",
		"thumb_longview": "",
		"thumbnail": "",
		"thumb_ver": "",
		"thumb_hor": "",
		"thumb_series": [],
		"cover": "",
		"webp_count": 0,
		"webp": "",
		"preview": ""
	},
	"overwrite": false,
	"pool": false,
	
}
```

> 返回示例(code: 0表示成功 ， 其他的都是失败)

```
{
    "code": 0,
    "msg": "error message"
}
```


##   修改状态 /video/status/update
`POST`

> header
-  Content-Type: "application/json"

> data

```
{
    identifier = identifier
    user = user
    rule = rulename
    status = 0  #     1: 处理中   2: 处理成功 3， 审核中   4， 等待资源
    msg = ""
}
```

> 返回示例(code: 0表示成功 ， 其他的都是失败)

```
{
    "code": 0,
    "msg": "error message"
}
```
