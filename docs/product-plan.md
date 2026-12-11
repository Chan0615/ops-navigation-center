# CHAN导航中心产品规划

## 用户角色

| 角色 | 能力 |
|---|---|
| 普通用户 | 浏览系统、搜索、收藏、维护个人收藏排序 |
| 系统负责人 | 维护自己负责的系统信息、负责人和维护状态 |
| 管理员 | 维护全部系统、分类、标签、用户和权限 |

## 系统信息

- 系统名称
- 访问地址
- 图标或封面图
- 系统简介
- 系统负责人
- 分组（例如：客服平台、外网）
- 标签
- 健康状态
- 维护状态
- 排序权重

## 页面规划

- 登录页
- 导航首页
- 系统详情页
- 我的收藏
- 最近访问
- 系统管理
- 分类和标签管理
- 负责人维护
- 操作审计

## 首页布局

采用赛博运维门户风格：深色背景、霓虹青和紫色高亮、系统状态指示灯、卡片化系统入口和全局搜索。

首页优先展示搜索框、常用收藏、最近访问、系统分类和维护公告。

## API 规划

```text
GET    /api/v1/navigation/home
GET    /api/v1/systems
POST   /api/v1/systems
PUT    /api/v1/systems/{id}
DELETE /api/v1/systems/{id}
POST   /api/v1/systems/{id}/favorite
DELETE /api/v1/systems/{id}/favorite
GET    /api/v1/categories
GET    /api/v1/tags
GET    /api/v1/me
```
