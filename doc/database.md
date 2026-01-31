# 数据库表

## user 用户表表

|  字段名   | 类型  | 默认值 | 说明 |
|  ----  | ----  | ----  | ----  | 
| id  | int |  0  |  自增 |
| username  | varchar(50) |    |  用户名 |
| nickname  | varchar(50) |    |  昵称 |
| password  | varchar(100) |    |  密码 |
| avatar  | varchar(255) |    |  个人头像 |
| created  | int |  0  |  创建时间 |

## serverinfo 服务器信息表

|  字段名   | 类型  | 默认值 | 说明 |
|  ----  | ----  | ----  | ----  | 
| id  | int |  0  |  自增 |
| uid  | int |  0  |  用户id |
| name  | varchar(30) |    |  名称 |
| info  | json |    |  服务器信息 |
| create_time  | int |  0  |  密码 |
| update_time  | int |  0  |  创建时间 |


## subcategory 子分类表

|  字段名   | 类型  | 默认值 | 说明 |
|  ----  | ----  | ----  | ----  | 
| id  | int |  0  |  自增 |
| category_id  | int |  0  |  用户id |
| name  | varchar(30) |    |  名称 |


## ruletype 表(保留表)

|  字段名   | 类型  | 默认值 | 说明 |
|  ----  | ----  | ----  | ----  | 
| id  | int |  0  |  自增 |
| typ  | int |  0  |  规则类型 |


## rule 规则表

|  字段名   | 类型  | 默认值 | 说明 |
|  ----  | ----  | ----  | ----  | 
| id  | int |  0  |  自增 |
| uid  | int |  0  |  用户id |
| rule  | json |    |  规则 |
| disable  | boolean |  false  |  是否禁用 |
| create_time  | int | 0   |  创建时间 |
| update_time  | varcharint |  0  |  修改时间 |
| rule_type  | int |  0  |  规则类型(保留字段) |



## resolving 分辨率表

|  字段名   | 类型  | 默认值 | 说明 |
|  ----  | ----  | ----  | ----  | 
| id  | int |  0  |  自增 |
| resolving  | int |  1080  |  分辨率 |



## episode 集数表

|  字段名   | 类型  | 默认值 | 说明 |
|  ----  | ----  | ----  | ----  | 
| id  | int |  0  |  自增 |
| video_id  | int |  0  |  视频id |
| update_time  | int |    |  修改时间 |
| create_time  | int |    |  创建时间 |
| num  | int |  false  |  当前集数 |
| name  | int |    |  标题名 |
| play_url  | varchar(255) |    |  播放地址 |
| download_url  | varchar(255) |    |  下载地址 |
| thumb_longview  | varchar(255) |    |  大长图 |
| thumbnail  | varchar(255) |    |  缩略图 |
| thumb_ver  | varchar(255) |    |  纵向缩略图 |
| thumb_hor  | varchar(255) |    |  横向缩略图 |
| duration  | int |  0  |  视频时间 |
| thumb_series  | int |  0  |  缩略图个数 |
| cover  | varchar(255) |    |  封面图 |
| webp  | varchar(255) |    |  动态图 |
| preview  | varchar(255) |    |  试看地址 |
| script_status  | int |  0  |  脚本状态 |
| info  | varchar(255) |    |  信息 |



## video 视频表

|  字段名   | 类型  | 默认值 | 说明 |
|  ----  | ----  | ----  | ----  | 
| id  | int |  0  |  自增 |
| uid  | int |  0  |  用户id |
| identifier  | int |    |  修改时间 |
| title  | int |    |  创建时间 |
| category_id  | int |  false  |  当前集数 |
| is_end  | int |    |  标题名 |
| subcategory_ids  | varchar(255) |    |  播放地址 |
| filename  | varchar(255) |    |  下载地址 |
| rule_id  | varchar(255) |    |  大长图 |
| count  | varchar(255) |    |  缩略图 |
| create_time  | varchar(255) |    |  纵向缩略图 |
| update_time  | varchar(255) |    |  横向缩略图 |
| performer  | int |  0  |  视频时间 |
| actors  | json |  0  |  演员 |



## actor (演员表)

|  字段名   | 类型  | 默认值 | 说明 |
|  ----  | ----  | ----  | ----  | 
| id  | int |  0  |  自增 |
| name  | varchar(80) |    |  演员表 |


## performer (导演表)

|  字段名   | 类型  | 默认值 | 说明 |
|  ----  | ----  | ----  | ----  | 
| id  | int |  0  |  自增 |
| name  | varchar(80) |    |  导演 |



## role (角色表)

|  字段名   | 类型  | 默认值 | 说明 |
|  ----  | ----  | ----  | ----  | 
| id  | int |  0  |  自增 |
| name  | varchar(20) |    |  权限名 |



## category (分类表)

|  字段名   | 类型  | 默认值 | 说明 |
|  ----  | ----  | ----  | ----  | 
| id  | int |  0  |  自增 |
| english  | varchar(30) |    |  英文路径 |
| name  | varchar(30) |    |  分类名 |