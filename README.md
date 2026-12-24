# ai-domains

将 [v2fly/domain-list-community 的 category-ai-!cn](https://github.com/v2fly/domain-list-community/blob/master/data/category-ai-!cn) 转成 AdGuard Home 和 sing-box 两种订阅，每周从同一份数据生成并更新。

## 订阅地址

### AdGuard Home

```text
https://raw.githubusercontent.com/Jafee/ai-domains/main/adguard.txt
```

在 AdGuard Home 的「过滤器 → DNS 黑名单 → 添加黑名单 → 添加自定义列表」中填写该地址。订阅者只需要 `adguard.txt` 的 Raw 地址。

### sing-box

```text
https://raw.githubusercontent.com/Jafee/ai-domains/main/rule.json
```

已有订阅需将规则集的 `url` 改为上面的新地址，标签及 DNS、路由动作可以保持不变。

使用远程规则集（`type: remote`，`format: source`）订阅。`rule.json` 只提供 `domain_suffix` 和 `domain_regex` 匹配条件，具体动作由订阅者在自己的 DNS 和路由配置中设置。不要把它当作完整配置启动。

两种订阅覆盖相同的逻辑规则。为支持带末尾点的完整域名，sing-box 规则集额外包含 `example.org.` 这类写法，正则也允许末尾点。这些写法不重复计入 `metadata.json`。

## 自动更新

- `.github/workflows/update.yml`：每周一北京时间／新加坡时间 **08:17** 自动运行，也可在 Actions 的 **Update AI domains → Run workflow** 手动触发。
- 先运行测试，再从上游 `master` 获取最新 commit，读取该 commit 的数据归档，生成 `adguard.txt`、`rule.json`、`sources.json` 和 `metadata.json`。
- 联网更新时，若规则总数比上次减少至少 20%，生成器会在写入前停止。确认上游变动合理后，可人工审核新快照并离线重建。发布前还会检查两种格式的一致性，并用 Go 编译正则。
- 输出发生变化时，使用 GitHub 自动提供的仓库令牌提交到默认分支。无需配置个人访问令牌或额外 Secrets。
- 下载、解析或校验失败时任务失败，GitHub 中的上一版订阅文件保持可用。

第一次上传后，手动运行一次 **Update AI domains**，将附带的初始快照更新成固定 commit 的最新数据。工作流需要放在默认分支，并允许 `contents: write`。如果仓库规则要求通过 PR 合并或组织禁止 Actions 写入，需允许这个更新任务直接提交，才能按当前方式自动更新。

[GitHub 定时任务](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#schedule)可能延迟；公开仓库连续 60 天没有活动时，定时工作流可能被自动禁用，可在 Actions 页面重新启用。

## 转换规则

| 上游语法 | AdGuard 输出 |
| --- | --- |
| 裸域名、`domain:example.com` | `\|\|example.com^` |
| `full:api.example.com` | `\|\|api.example.com^`，按本仓库要求同时屏蔽子域名 |
| `include:列表名` | 递归展开，检测缺失文件和循环引用 |
| `include:列表名 @属性 @-属性` | 只包含符合全部属性条件的条目 |
| `&分类名` | 处理上游条目对分类的归属，包括没有同名文件的分类 |
| `keyword:` | 转成域名匹配正则 |
| `regexp:` | 转成 AdGuard 正则，将主机名起始锚点扩展为域名层级边界 |

`||example.com^` 屏蔽域名本身及其任意层级子域名，见 [AdGuard 官方语法](https://adguard-dns.io/kb/general/dns-filtering-syntax/)。除 `local-rules.txt` 里手工列出的条目外，不额外添加上游分类以外的服务，也不将具体 CDN 主机扩大成整个 CDN 的根域名。上游若出现无法正确转换的语法，更新会失败并保留旧版本，不会跳过条目后发布残缺列表。

## 本地附加规则

`local-rules.txt` 用来补充上游分类尚未收录、但需要屏蔽的具体主机，例如 `aws-external-anthropic.<区域>.api.aws` (Anthropic 在 AWS 上的 API 入口)。语法与上游 v2fly 数据文件相同：每行一条 `domain:`、`full:`、`regexp:`、`keyword:` 或裸域名，`#` 之后为注释；不支持 `include:`、`@属性` 和 `&分类`，出现即更新失败。

本地规则与上游规则合并去重后同步写入 `adguard.txt` 和 `rule.json`。本地规则数量记在 `adguard.txt` 头部的 `! Local additions:` 和 `metadata.json` 的 `local_rule_count` 中。`sources.json` 只保存上游数据。文件缺失时更新失败并保留旧版本。修改后运行 `python3 scripts/update.py --snapshot sources.json` 重新生成并一起提交，否则 CI 的 `--check` 会失败。

Claude 补充域名取自 [Net.Coffee 的域名列表](https://ip.net.coffee/claude/site.html)，包括身份核验表中的三个域名。只补充具体域名，沿用本仓库的子域名匹配规则，不引入关键词、IP 段、ASN 或 NTP 分类。Google 地图、Persona、Sentry、Intercom 等服务由多个应用共用，其他应用访问这些域名时也会命中两份订阅。

## 本地生成和验证

生成器使用 Python 3.10+ 标准库。额外的正则校验使用 Go 标准库。

```sh
# 拉取最新上游并生成订阅
python3 scripts/update.py

# 从仓库内快照离线重建
python3 scripts/update.py --snapshot sources.json

# 检查生成文件是否与快照一致
python3 scripts/update.py --snapshot sources.json --check
go run scripts/check_regex.go < rule.json

# 运行测试
python3 -m unittest discover -s tests -v
```

`metadata.json` 记录规则数量、固定的上游 commit 和文件哈希；`sources.json` 保存本次生成用到的规则数据，可离线复现。每次联网更新都固定到同一个上游 commit，避免跨版本混用数据。

上游域名数据来自 v2fly/domain-list-community，采用 MIT 许可，原许可见 [licenses/v2fly-domain-list-community.txt](licenses/v2fly-domain-list-community.txt)。
