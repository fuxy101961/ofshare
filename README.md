# ofshare - Open File Share

轻量级开源文件分享系统。单二进制部署，SQLite 存储，支持密码保护和直接下载链接。

## 功能

- **管理端**：登录认证、文件上传、自动生成随机访问码和密码、分页管理文件列表
- **展示端**：密码验证访问、文件预览和下载
- **直接下载链接**：通过 `{host}/ofs/{code}?pwd={password}` 直接下载文件

## 快速开始

### 编译

```bash
# 本地编译
make build-local

# 交叉编译 Linux amd64
make build
```

### 配置

编辑 `config.yaml`：

```yaml
server:
  host: "0.0.0.0"
  port: 8080
  base_url: "http://your-domain.com:8080"

admin:
  username: "admin"
  password: "your-secure-password"

storage:
  upload_dir: "./uploads"
  max_file_size: 104857600    # 100MB

jwt:
  secret: "change-this-to-random-string"
  expire_hours: 24

database:
  path: "./ofshare.db"
```

### 运行

```bash
./ofshare
# 或指定配置文件路径
./ofshare /path/to/config.yaml
```

访问 `http://localhost:8080/admin/login` 进入管理后台。

## 部署到 Ubuntu

### 方式一：直接部署

```bash
# 1. 上传二进制和配置文件到服务器
scp ofshare config.yaml user@server:/opt/ofshare/

# 2. 赋予执行权限
ssh user@server "chmod +x /opt/ofshare/ofshare"

# 3. 安装 systemd 服务
scp ofshare.service user@server:/etc/systemd/system/
ssh user@server "sudo systemctl daemon-reload && sudo systemctl enable ofshare && sudo systemctl start ofshare"

# 4. 查看状态
ssh user@server "sudo systemctl status ofshare"
```

### 方式二：Docker 部署

```bash
# 构建镜像
make docker

# 运行容器
make docker-run
```

## API

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/login` | 管理员登录 |
| POST | `/api/upload` | 上传文件（需认证） |
| GET | `/api/files?page=1&size=20` | 文件列表（需认证） |
| DELETE | `/api/files/:id` | 删除文件（需认证） |
| GET | `/ofs/:code` | 访问分享页面（输入密码） |
| GET | `/ofs/:code?pwd=xxx` | 直接下载文件 |
| POST | `/ofs/:code/verify` | 验证密码 |

## 链接格式

上传文件后会生成两种链接：

- **访问链接**：`{base_url}/ofs/{code}` — 打开密码输入页面
- **直接下载链接**：`{base_url}/ofs/{code}?pwd={password}` — 直接下载文件

## License

MIT
