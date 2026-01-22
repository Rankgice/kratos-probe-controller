CREATE TABLE `tasks` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `name` varchar(128) NOT NULL COMMENT '任务名称',
  `url` varchar(1024) NOT NULL COMMENT '探测目标URL',
  `method` varchar(16) NOT NULL DEFAULT 'GET' COMMENT '请求方法: GET/POST/TCP',
  `headers` json DEFAULT NULL COMMENT 'HTTP Headers (JSON格式)',
  `body` text COMMENT '请求体',
  `keyword_check` varchar(255) DEFAULT '' COMMENT '响应体关键字检查',
  `cron_spec` varchar(64) NOT NULL COMMENT 'Cron 表达式 (如 */1 * * * *)',
  `timeout_sec` int(11) NOT NULL DEFAULT '5' COMMENT '超时时间(秒)',
  `expected_code` int(11) DEFAULT '200' COMMENT '期望状态码',
  `status` tinyint(4) NOT NULL DEFAULT '1' COMMENT '状态: 1-启用, 0-停用',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='探测任务表';

CREATE TABLE `alert_rules` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `task_id` bigint(20) unsigned NOT NULL COMMENT '关联任务ID',
  `condition_type` varchar(32) NOT NULL COMMENT '条件类型: failure_rate(失败率), latency_avg(平均延迟), ssl_expiry(证书过期)',
  `threshold` float NOT NULL COMMENT '阈值 (如 0.2 表示 20% 失败率, 300 表示 300ms)',
  `channel_type` varchar(32) NOT NULL COMMENT '通知渠道: webhook, email, sms',
  `channel_config` json NOT NULL COMMENT '渠道配置 (如 Webhook URL, Email 地址)',
  `is_enabled` tinyint(1) NOT NULL DEFAULT '1',
  PRIMARY KEY (`id`),
  KEY `idx_task` (`task_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='告警规则表';

CREATE TABLE `probe_history` (
  `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
  `task_id` bigint(20) unsigned NOT NULL COMMENT '关联任务ID',
  `city` varchar(64) NOT NULL COMMENT '执行探测的城市',
  `agent_id` varchar(128) NOT NULL COMMENT '执行探测的Agent标识',
  `status_code` int(11) NOT NULL COMMENT '实际响应码',
  `latency_ms` int(11) NOT NULL COMMENT '耗时(ms)',
  `error_msg` varchar(512) DEFAULT '' COMMENT '错误信息',
  `is_success` tinyint(1) NOT NULL COMMENT '是否符合预期 (1/0)',
  `trace_details` json DEFAULT NULL COMMENT '存储 DNS, TCP, TLS, TTFB 等详细指标',
  `ssl_days` int(11) DEFAULT NULL COMMENT '证书剩余天数',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_task_time` (`task_id`, `created_at`),
  KEY `idx_city_time` (`city`, `created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='探测历史记录表';
