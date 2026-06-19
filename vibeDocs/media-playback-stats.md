# 媒体浏览、播放与统计模块

## 模块边界

- Emby Service 负责媒体库业务 API：继续观看、分类视频、视频详情、剧集结构、播放进度回传和播放 URL 生成。
- Player Service 负责 mpv 路径检测、mpv 进程启动、IPC socket / named pipe 以及播放会话生命周期。
- Stream Proxy Service 负责本地随机端口转发媒体流给 mpv，并统计字节数。
- Stats Service 负责 `/data/stats.db` 中的观看会话和流量统计。
- Account Service 保存账号级 HTTP / HTTPS 代理设置。

## 第一阶段行为

- 继续观看数据来自 Emby Server，不做本地伪造。
- 分类页支持分页、排序、筛选。
- 视频详情页支持清晰度 / 媒体源选择。
- 电视剧详情页展示季 / 集列表。
- 播放只做 Direct Play，不做转码。
- mpv 由 Go 后端启动并通过 IPC 控制，前端不处理播放 URL 或媒体流。
- mpv 路径通过设置页配置，支持手动路径、PATH 查找和 `mpv --version` 检测。
- mpv 播放走 Go 本地转发代理，转发服务使用随机 localhost 端口。
- 播放进度每 10 秒回传 Emby，停止时补一次最终进度。
- 观看时间第一阶段按播放会话开始 / 结束粗略统计，不排除暂停时间。
