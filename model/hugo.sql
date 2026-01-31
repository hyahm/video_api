CREATE TABLE `audio_upload` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `identifier` varchar(255) CHARACTER SET utf8mb4 NOT NULL DEFAULT '' COMMENT '唯一标志',
  `title` varchar(255) CHARACTER SET utf8mb4 NOT NULL DEFAULT '' COMMENT '标题',
  `cat` int(11) DEFAULT '0' COMMENT '一级分类',
  `subcat` varchar(255) CHARACTER SET utf8mb4 DEFAULT '' COMMENT '二级分类',
  `uid` int(11) NOT NULL DEFAULT '0',
  `add_time` timestamp NULL DEFAULT CURRENT_TIMESTAMP,
  `image_url` varchar(255) CHARACTER SET utf8mb4 DEFAULT '',
  `video_url` varchar(255) CHARACTER SET utf8mb4 DEFAULT '',
  `actor` varchar(255) CHARACTER SET utf8mb4 DEFAULT '' COMMENT '作者',
  `file_name` varchar(255) CHARACTER SET utf8mb4 DEFAULT '' COMMENT '文件名',
  `rule` int(11) DEFAULT '0' COMMENT '水印规则',
  `is_force` tinyint(2) DEFAULT '0' COMMENT '是否强制处理，0否，1是',
  `update_time` timestamp NULL DEFAULT CURRENT_TIMESTAMP,
  `status` tinyint(4) DEFAULT '0' COMMENT '0未审核，1审核成功，2审核失败',
  `err_content` text COMMENT '失败原因',
  `isupload` tinyint(11) DEFAULT '0' COMMENT '1 true, 0 false',
  `created` int(11) NOT NULL DEFAULT '0',
  `subcate` json DEFAULT NULL,
  `ftp_id` int(11) NOT NULL DEFAULT '4',
  `play_domain` varchar(50) NOT NULL DEFAULT '',
  `api_domain` varchar(50) NOT NULL DEFAULT '',
  `typ` int(11) NOT NULL DEFAULT '0',
  PRIMARY KEY (`id`),
  KEY `created` (`created`),
  KEY `update_time` (`update_time`)
) ENGINE=InnoDB AUTO_INCREMENT=338490 DEFAULT CHARSET=utf8mb4;


CREATE TABLE `category` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `english` varchar(30) NOT NULL DEFAULT '',
  `name` varchar(30) NOT NULL DEFAULT '',
  `server_id` int(11) NOT NULL DEFAULT '0',
  `uids` json DEFAULT NULL,
  `subcate` json DEFAULT NULL,
  `uid` int(11) NOT NULL DEFAULT '0',
  `pid` int(11) NOT NULL DEFAULT '0',
  PRIMARY KEY (`id`),
  UNIQUE KEY `name` (`name`)
) ENGINE=InnoDB AUTO_INCREMENT=215 DEFAULT CHARSET=utf8mb4;

CREATE TABLE `chat` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `uid` int(11) NOT NULL DEFAULT '0',
  `members` json DEFAULT NULL,
  `avatar` varchar(255) CHARACTER SET utf8mb4 NOT NULL DEFAULT '',
  `nickname` varchar(255) CHARACTER SET utf8mb4 NOT NULL DEFAULT '',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=2 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE `config` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `name` varchar(20) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '',
  `config` json DEFAULT NULL,
  `new` tinyint(1) NOT NULL DEFAULT '0',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=2 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE `configs` (
  `id` int(11) unsigned NOT NULL AUTO_INCREMENT,
  `name` varchar(64) NOT NULL DEFAULT '' COMMENT '名称',
  `title` varchar(32) NOT NULL DEFAULT '' COMMENT '标题',
  `group` varchar(32) NOT NULL DEFAULT '' COMMENT '配置分组',
  `type` varchar(32) NOT NULL DEFAULT '' COMMENT '类型',
  `value` text COMMENT '配置值',
  `options` text NOT NULL COMMENT '配置项',
  `tips` varchar(256) NOT NULL DEFAULT '' COMMENT '配置提示',
  `create_time` int(11) unsigned NOT NULL DEFAULT '0' COMMENT '创建时间',
  `update_time` int(11) unsigned NOT NULL DEFAULT '0' COMMENT '更新时间',
  `sort` int(11) NOT NULL DEFAULT '100' COMMENT '排序',
  `status` tinyint(2) NOT NULL DEFAULT '1' COMMENT '状态：0禁用，1启用',
  PRIMARY KEY (`id`)
) ENGINE=MyISAM AUTO_INCREMENT=45 DEFAULT CHARSET=utf8mb4 COMMENT='系统配置表';

CREATE TABLE `defaultresource` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `resource_id` int(11) NOT NULL DEFAULT '0',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=2 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE `doc` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `title` varchar(50) NOT NULL DEFAULT '',
  `text` text,
  `perm` int(11) NOT NULL DEFAULT '0',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=11 DEFAULT CHARSET=utf8mb4;


CREATE TABLE `ftpuser` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `user` varchar(20) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '',
  `password` varchar(255) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '',
  `ftp_id` int(11) NOT NULL DEFAULT '0',
  `user_id` int(11) NOT NULL DEFAULT '0',
  `uid` int(11) NOT NULL DEFAULT '0',
  `project_id` int(11) NOT NULL DEFAULT '0',
  PRIMARY KEY (`id`),
  UNIQUE KEY `user` (`user`,`ftp_id`)
) ENGINE=InnoDB AUTO_INCREMENT=33 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE `image` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `identifier` varchar(100) CHARACTER SET utf8mb4 NOT NULL DEFAULT '',
  `name` varchar(255) CHARACTER SET utf8mb4 NOT NULL DEFAULT '',
  `title` varchar(255) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '',
  `filename` varchar(255) CHARACTER SET utf8mb4 NOT NULL DEFAULT '',
  `actor` varchar(255) CHARACTER SET utf8mb4 NOT NULL DEFAULT '',
  `uploader` varchar(255) CHARACTER SET utf8mb4 NOT NULL DEFAULT '',
  `category_id` int(11) NOT NULL DEFAULT '0',
  `uid` int(11) NOT NULL DEFAULT '0',
  `rule_id` int(11) NOT NULL DEFAULT '0',
  `comefrom` int(11) NOT NULL DEFAULT '0',
  `subcategory_ids` json DEFAULT NULL,
  `overwrite` tinyint(1) NOT NULL DEFAULT '0',
  `dryrun` tinyint(1) NOT NULL DEFAULT '0',
  `isupload` tinyint(1) NOT NULL DEFAULT '0',
  `post_id` int(11) NOT NULL DEFAULT '0',
  `create_time` int(11) NOT NULL DEFAULT '0',
  `update_time` int(11) NOT NULL DEFAULT '0',
  `status` int(11) NOT NULL DEFAULT '0',
  `msg` varchar(255) CHARACTER SET utf8mb4 NOT NULL DEFAULT '',
  `url` varchar(255) CHARACTER SET utf8mb4 NOT NULL DEFAULT '',
  `thumb_series` json DEFAULT NULL,
  `isspider` tinyint(1) NOT NULL DEFAULT '0',
  `upload_id` int(11) NOT NULL DEFAULT '0',
  PRIMARY KEY (`id`),
  KEY `uid` (`uid`),
  KEY `identifier` (`identifier`),
  KEY `title` (`title`)
) ENGINE=InnoDB AUTO_INCREMENT=18 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE `message` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `uid` int(11) NOT NULL DEFAULT '0',
  `send_time` int(11) NOT NULL DEFAULT '0',
  `context` text COLLATE utf8mb4_unicode_ci,
  `receive_id` int(11) NOT NULL DEFAULT '0',
  `send_id` int(11) NOT NULL DEFAULT '0',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=14 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE `pages` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `name` varchar(100) NOT NULL DEFAULT '',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=3 DEFAULT CHARSET=utf8mb4;


CREATE TABLE `permission` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `remark` varchar(200) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '',
  `page` varchar(20) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=10 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;


INSERT INTO `permission` VALUES (1,'影片池页面','pool'),(2,'上传审核页','upload'),(3,'分类管理页','category'),(4,'视频管理页','video'),(5,'上架审核','spider');

CREATE TABLE `postparam` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `duration` int(11) NOT NULL DEFAULT '0',
  `play_url` varchar(255) NOT NULL DEFAULT '',
  `download_url` varchar(255) NOT NULL DEFAULT '',
  `thumb_longview` varchar(255) NOT NULL DEFAULT '',
  `thumbnail` varchar(255) NOT NULL DEFAULT '',
  `thumb_ver` varchar(255) NOT NULL DEFAULT '',
  `thumb_hor` varchar(255) NOT NULL DEFAULT '',
  `thumb_series` json DEFAULT NULL,
  `cover` varchar(255) NOT NULL DEFAULT '',
  `webp_count` int(11) NOT NULL DEFAULT '0',
  `webp` varchar(255) NOT NULL DEFAULT '',
  `preview` varchar(255) NOT NULL DEFAULT '',
  `part_video` varchar(255) NOT NULL DEFAULT '',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=411523 DEFAULT CHARSET=utf8mb4;

CREATE TABLE `project` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `server_id` int(11) NOT NULL DEFAULT '0' COMMENT '服务器id',
  `download_path` varchar(255) DEFAULT '' COMMENT '视频地址',
  `play_path` varchar(255) DEFAULT '' COMMENT 'hls',
  `thumbnail_path` varchar(255) DEFAULT '' COMMENT '缩略图',
  `cover_path` varchar(255) DEFAULT '' COMMENT '封面图',
  `preview_path` varchar(255) DEFAULT '' COMMENT '预览长图',
  `name` varchar(255) DEFAULT '' COMMENT '服务器名称',
  `download_url` varchar(255) DEFAULT '' COMMENT '视频地址',
  `play_url` varchar(255) DEFAULT '' COMMENT 'hls',
  `thumbnail_url` varchar(255) DEFAULT '' COMMENT '缩略图',
  `cover_url` varchar(255) DEFAULT '' COMMENT '封面图',
  `preview_url` varchar(255) DEFAULT '' COMMENT '预览长图',
  `uids` json DEFAULT NULL,
  `uid` int(11) NOT NULL DEFAULT '0',
  `dir` varchar(50) NOT NULL DEFAULT '',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=56 DEFAULT CHARSET=utf8mb4;

CREATE TABLE `resolve` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `resolve` varchar(10) NOT NULL DEFAULT 'auto',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=4 DEFAULT CHARSET=utf8mb4;

CREATE TABLE `resource` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `name` varchar(20) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '',
  `user` varchar(20) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '',
  `ip` varchar(36) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '',
  `domain` varchar(255) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '',
  `root` varchar(100) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=10 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE `role` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `name` varchar(20) NOT NULL DEFAULT '',
  `roles` json DEFAULT NULL,
  `remark` varchar(100) NOT NULL DEFAULT '',
  `multiple` tinyint(1) DEFAULT '0',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=20 DEFAULT CHARSET=utf8mb4;

INSERT INTO `role` VALUES (4,'上传审核','[3]','只审核上传的视频或图片',0),(5,'发片手带公共池','[1, 4, 8]','发片手带公共池',0),(7,'发片手不带公共池','[4, 8]','发片手不带公共池',0),(8,'爬虫 审核员','[2]','爬虫审核员',0),(15,'管理员','[9]','管理员',0),(19,'全能手','[1, 3, 4, 8]','发片手+审核',0);

CREATE TABLE `roles` (
  `id` mediumint(8) unsigned NOT NULL AUTO_INCREMENT,
  `name` varchar(50) NOT NULL DEFAULT '' COMMENT '角色名',
  `nodes` varchar(255) NOT NULL DEFAULT '' COMMENT '权限',
  `rmk` varchar(255) DEFAULT NULL,
  `status` tinyint(1) NOT NULL DEFAULT '1',
  `sort` smallint(3) NOT NULL DEFAULT '0',
  `roles` json DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=11 DEFAULT CHARSET=utf8mb4 COMMENT='角色表';

CREATE TABLE `rule` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `uid` int(11) NOT NULL DEFAULT '0',
  `name` varchar(30) NOT NULL DEFAULT '',
  `value` json DEFAULT NULL,
  `disable` tinyint(1) NOT NULL DEFAULT '0',
  `rule_type` int(11) NOT NULL DEFAULT '0' COMMENT '规则类型 0视频规则，1图片规则',
  PRIMARY KEY (`id`),
  UNIQUE KEY `name` (`name`)
) ENGINE=InnoDB AUTO_INCREMENT=250 DEFAULT CHARSET=utf8mb4;


CREATE TABLE `server_list` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `server_ip` varchar(255) DEFAULT '' COMMENT '???ip??',
  `create_time` int(11) DEFAULT '0',
  `title` varchar(255) DEFAULT '' COMMENT '?????',
  `uids` json DEFAULT NULL,
  `endpoint` varchar(255) NOT NULL DEFAULT '',
  `access_key_id` varchar(50) NOT NULL DEFAULT '',
  `access_key_secret` varchar(60) NOT NULL DEFAULT '',
  `bucket` varchar(100) NOT NULL DEFAULT '',
  `server_type` int(11) NOT NULL DEFAULT '0',
  `region`  varchar(50) NOT NULL DEFAULT '',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=40 DEFAULT CHARSET=utf8mb4;



CREATE TABLE `ftp_server` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `name` varchar(50) DEFAULT NULL,
  `ip` varchar(20) DEFAULT NULL,
  `folder` varchar(255) DEFAULT NULL COMMENT '/home/u5',
  `create_time` int(11) DEFAULT NULL,
  `update_time` int(11) DEFAULT NULL COMMENT ' ',
  `ssh_port` int(11) NOT NULL DEFAULT '22',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=7 DEFAULT CHARSET=utf8mb4;


CREATE TABLE `subcategory` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `name` varchar(30) NOT NULL DEFAULT '',
  PRIMARY KEY (`id`),
  UNIQUE KEY `cate_id` (`name`),
  UNIQUE KEY `name` (`name`)
) ENGINE=InnoDB AUTO_INCREMENT=706 DEFAULT CHARSET=utf8mb4;

CREATE TABLE `syslogs` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `username` varchar(50) NOT NULL DEFAULT '0',
  `remark` tinytext NOT NULL COMMENT '操作内容',
  `action_time` int(11) NOT NULL DEFAULT '0' COMMENT '操作时间',
  `action_ip` varchar(20) NOT NULL DEFAULT '' COMMENT '操作IP',
  `table` varchar(30) NOT NULL DEFAULT '' COMMENT '操作数据表',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='系统日志';

CREATE TABLE `users` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `role_id` int(11) NOT NULL DEFAULT '0',
  `username` varchar(50) CHARACTER SET utf8mb4 NOT NULL DEFAULT '' COMMENT '登录名',
  `nickname` varchar(50) CHARACTER SET utf8mb4 DEFAULT NULL COMMENT '昵称',
  `password` char(32) CHARACTER SET utf8mb4 NOT NULL DEFAULT '' COMMENT '登录密码',
  `pwd_view` varchar(50) CHARACTER SET utf8mb4 NOT NULL DEFAULT '',
  `code` char(5) CHARACTER SET utf8mb4 NOT NULL DEFAULT '' COMMENT '密码加强',
  `avatar` varchar(150) CHARACTER SET utf8mb4 DEFAULT '' COMMENT '头像',
  `login_time` int(11) NOT NULL DEFAULT '0' COMMENT '最后登录时间',
  `create_time` int(11) NOT NULL DEFAULT '0',
  `update_time` int(11) NOT NULL DEFAULT '0',
  `user_cate_id` int(11) NOT NULL DEFAULT '0' COMMENT 'ID  ftp_server',
  `iv` varchar(255) CHARACTER SET utf8mb4 DEFAULT NULL COMMENT '生成IV',
  `key_name` varchar(50) CHARACTER SET utf8mb4 DEFAULT NULL,
  `key_url` varchar(255) CHARACTER SET utf8mb4 DEFAULT '' COMMENT 'key路径',
  `token` varchar(200) CHARACTER SET utf8mb4 DEFAULT '' COMMENT 'token',
  `post_url` varchar(255) NOT NULL DEFAULT '',
  `master_id` int(11) unsigned DEFAULT '0' COMMENT '上级账号（上传手）',
  `create_id` int(11) NOT NULL DEFAULT '0',
  `friends` json DEFAULT NULL,
  `chats` json DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `username` (`username`) USING BTREE
) ENGINE=InnoDB AUTO_INCREMENT=120 DEFAULT CHARSET=utf8mb4 COMMENT='用户表';

insert into users values(1, 1, 'admin', '超级管理员','f1997219e676fdc85622250df093cf99', 'S7aMN1UMlb#4JTMX$j', '74514', '', 0,0,0,0,'','','','','',0,0,'[105]',null);

 CREATE TABLE `video` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `identifier` varchar(100) CHARACTER SET utf8mb4 NOT NULL DEFAULT '',
  `name` varchar(255) CHARACTER SET utf8mb4 NOT NULL DEFAULT '',
  `title` varchar(255) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '',
  `filename` varchar(255) CHARACTER SET utf8mb4 NOT NULL DEFAULT '',
  `actor` varchar(255) CHARACTER SET utf8mb4 NOT NULL DEFAULT '',
  `uploader` varchar(255) CHARACTER SET utf8mb4 NOT NULL DEFAULT '',
  `category_id` int(11) NOT NULL DEFAULT '0',
  `uid` int(11) NOT NULL DEFAULT '0',
  `rule_id` int(11) NOT NULL DEFAULT '0',
  `comefrom` int(11) NOT NULL DEFAULT '0',
  `subcategory_ids` json DEFAULT NULL,
  `overwrite` tinyint(1) NOT NULL DEFAULT '0',
  `pool` tinyint(1) NOT NULL DEFAULT '0',
  `shelves` tinyint(1) NOT NULL DEFAULT '0',
  `isupload` tinyint(1) NOT NULL DEFAULT '0',
  `post_id` int(11) NOT NULL DEFAULT '0',
  `create_time` int(11) NOT NULL DEFAULT '0',
  `update_time` int(11) NOT NULL DEFAULT '0',
  `status` int(11) NOT NULL DEFAULT '0',
  `msg` varchar(255) CHARACTER SET utf8mb4 NOT NULL DEFAULT '',
  `isspider` tinyint(1) NOT NULL DEFAULT '0',
  `upload_id` int(11) NOT NULL DEFAULT '0',
  `owner_id` int(11) NOT NULL DEFAULT '0',
  `resource_id` int(11) NOT NULL DEFAULT '0',
  `cut_times` int(11) NOT NULL DEFAULT '0',
  `size` bigint(20) NOT NULL DEFAULT '0',
  `project_id` int(11) NOT NULL DEFAULT '0',

  PRIMARY KEY (`id`),
  UNIQUE KEY `videoindex` (`identifier`,`uid`,`rule_id`),
  KEY `uid` (`uid`),
  KEY `identifier` (`identifier`),
  KEY `title` (`title`),
  KEY `update_time` (`update_time`),
  KEY `status` (`status`),
  KEY `create_time` (`create_time`)
) ENGINE=InnoDB AUTO_INCREMENT=520318 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
