# 登录与账号模块

## 模块边界

- Account Service 管理账号配置、账号选择、自动登录和本地持久化。
- Config Service 负责程序工作目录 `/config` 下的配置文件读写。
- Credential Service 负责密码加密和解密。
- Emby Service 只封装 Emby API，不参与播放控制。
- Wails Bridge 只做参数转发和结果返回。

## 第一阶段行为

- Emby 支持用户名 + 密码登录。
- WebDav / SMB 只作为 Type 占位，选择后显示暂未支持。
- Endpoint 必须由用户完整输入 `http://` 或 `https://`，并通过 URL 格式校验。
- 登录成功后保存账号，并立即拉取 Emby 媒体库。
- 媒体库拉取失败不影响登录，只返回错误用于页面展示。
- 应用启动时：
  - 没有账号则进入登录页。
  - 有账号则进入账号选择页。
  - 支持不登录直接进入媒体库页，未登录状态展示登录引导。

## 凭据存储

- 配置文件保存在程序工作目录的 `/config/accounts.json`。
- 未启用“记住密码”时，不保存密码和 AccessToken。
- 自动登录与记住密码强绑定。
- 密码使用三平台 machine id + HKDF-SHA256 + AES-256-GCM 加密。
- machine id 不暴露给前端，不写入日志，不直接作为密钥。
- 配置迁移到其他设备后可能无法解密，自动登录失败时提示重新登录。
