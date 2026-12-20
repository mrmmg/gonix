---
title: مرجع دستورها
weight: 1
---

`gonix help` همیشه فهرست مرجع و به‌روز است. این صفحه همان دستورها را بر اساس کار دسته‌بندی می‌کند.
دستورهای دارای **✎** پیکربندی را تغییر می‌دهند و `--dry-run` می‌پذیرند.

## هاست‌ها

| دستور | توضیح |
|---|---|
| `host list` | فهرست هاست‌ها |
| `host show <domain> [--raw]` | نمایش تنظیمات، یا پیکربندی خام |
| ✎ `host add <domain> (--upstream URL \| --group NAME \| --root DIR \| --redirect URL) [flags]` | ساخت و فعال‌کردن هاست |
| ✎ `host fix-names [--include-unmanaged]` | تغییر نام فایل‌هایی که پسوندشان را nginx لود نمی‌کند |
| ✎ `host set <domain> [flags]` | تغییر تنظیمات هاست |
| ✎ `host enable <domain>` / `host disable <domain>` | فعال‌کردن، یا غیرفعال‌کردن با نگه‌داشتن فایل |
| ✎ `host delete <domain> --yes` | حذف هاست (یک پشتیبان می‌ماند) |
| ✎ `host path add <domain> <path> (--upstream URL \| --group NAME) [--websocket]` | افزودن location ریورس‌پروکسی |
| ✎ `host path remove <domain> <path>` | حذف یک location |

پرچم‌های رایج `host add` / `host set`:

| پرچم | معنی |
|---|---|
| `--ssl NAME` | نام پوشه‌ی گواهی (`none` برای جداکردن) |
| `--http2`، `--http3`، `--force-https` | نسخه‌های HTTP و ریدایرکت HTTP به HTTPS |
| `--presets a,b` | [Presetها]({{< relref "../traffic" >}}) |
| `--ip-list`، `--country-list`، `--access-list`، `--rate-limit`، `--error-pages` | وصل‌کردن یک سیاست نام‌دار (`none` برای جداکردن) |
| `--satisfy any\|all` | لیست IP *یا* / *و* Basic Auth |
| `--alias NAME` (add) / `--aliases "a b"` (set) | نام‌های دامنه‌ی اضافه |
| `--websocket on\|off` | پشتیبانی از WebSocket |
| `--maintenance on\|off`، `--bypass "IP ..."` | حالت تعمیر |
| `--access-log`، `--error-log` | `on` یا `off` |
| `--connect-timeout`، `--read-timeout`، `--send-timeout`، `--max-body` | تنظیم پروکسی |
| `--code`، `--no-preserve-path` | کد وضعیت ریدایرکت و رفتار مسیر |
| `--no-forward-headers` | هدرهای `Host`/`X-Forwarded-*` را نفرست |
| `--disabled` | هاست را بدون فعال‌کردن بساز |

## کنترل دسترسی

| دستور | توضیح |
|---|---|
| `accesslist list` | فهرست لیست‌های Basic Auth |
| ✎ `accesslist create <name>` / `accesslist delete <name> --yes` | ساخت یا حذف لیست |
| ✎ `accesslist user add\|passwd <list> <user>` | افزودن کاربر یا تغییر رمز؛ رمز از ورودی استاندارد خوانده می‌شود، نه از آرگومان |
| ✎ `accesslist user remove <list> <user>` | حذف کاربر |
| ✎ `iplist create <name> --mode allow\|block --entries "IP/CIDR ..."` | ساخت لیست IP |
| ✎ `iplist add <name> <ip/cidr>` / `iplist remove <name> <ip/cidr>` | ویرایش لیست |
| ✎ `iplist delete <name> --yes` | حذف لیستِ بی‌استفاده |
| `iplist list` | فهرست لیست‌های IP |
| ✎ `country setup` | بارگذاری دیتابیس GeoIP |
| ✎ `country create <name> --mode allow\|block --countries "DE FR ..."` | ساخت لیست کشور |
| ✎ `country delete <name> --yes` | حذف لیستِ بی‌استفاده |
| `country list` | فهرست لیست‌های کشور |
| `realip show` | نمایش تنظیمات IP واقعی کاربر |
| ✎ `realip cloudflare [--refresh]` | اعتماد به کلودفلر |
| ✎ `realip custom --proxies "IP/CIDR ..." --header X-Forwarded-For\|X-Real-IP` | اعتماد به پروکسی‌های خودتان |
| ✎ `realip disable` | توقف اعتماد به هدرهای پروکسی |

## ترافیک، توزیع بار و stream

| دستور | توضیح |
|---|---|
| `preset list` | فهرست presetهای هاست |
| ✎ `ratelimit create <name> [--preset general\|api\|login] [--rate N --per s\|m --burst N --nodelay --conn N]` | ساخت محدودیت نرخ |
| ✎ `ratelimit delete <name> --yes` / `ratelimit list` | حذف / فهرست |
| ✎ `upstream create <name> --servers "host:port[ weight=N][ backup], ..." [--method round_robin\|least_conn\|ip_hash]` | ساخت گروه upstream |
| ✎ `upstream delete <name> --yes` / `upstream list` | حذف / فهرست |
| ✎ `stream setup` | ساخت بلاک `stream { }` |
| ✎ `stream create <name> --port N --backend host:port [--udp] [--ip-list NAME]` | ساخت پروکسی stream |
| ✎ `stream enable\|disable\|delete <name>` / `stream list` | مدیریت / فهرست |
| `errorpages list` | فهرست snippetهای صفحه‌ی خطا |
| ✎ `errorpages create\|update <name> --dir DIR --codes "404 502" [--template FILE --placeholder TEXT]` | ساخت یا تغییر snippet |
| ✎ `errorpages delete <name> --yes` | حذف snippet بی‌استفاده |

## مشاهده

| دستور | توضیح |
|---|---|
| `logs <domain> [--lines N] [--filter "status:5xx ip:... path:..."] [--summary] [--error]` | درخواست‌ها یا خطاهای اخیر |
| `audit [--lines N]` | آخرین تغییرهای ثبت‌شده در audit log |
| ✎ `web setup --hostname NAME [--user NAME] [--2fa] [--open [--for 15m]] [پرچم‌های web enable]` | راه‌اندازی یک‌باره در یک قدم: اگر admin وجود نداشته باشد می‌سازد (رمز از prompt یا stdin؛ ورود دومرحله‌ای فقط با `--2fa`)، سپس `web enable` را انجام می‌دهد و در صورت `--open` پنل را باز می‌کند. اجرای دوباره بی‌خطر است. TUI همین wizard را دارد: Web panel ← Set up the web panel |
| ✎ `web enable --hostname NAME [--listen ADDR] [--allow CIDR,...] [--window 15m] [--session 15m] [--tls-cert F --tls-key F] [--no-vhost]` | روشن‌کردن پنل وب و نوشتن هاست محافظت‌شدهٔ nginx آن (با `nginx -t` بررسی می‌شود و در خطا برگردانده می‌شود)؛ تا زمان باز‌کردن بسته می‌ماند؛ یک admin فعال لازم است. با `--no-vhost` و `--listen 127.0.0.1:PORT` پنل مستقیم روی `http://127.0.0.1:PORT/` در دسترس است (بدون TLS، `web.direct: true`)؛ با سوکت یونیکس، `--hostname` همان نامی است که پروکسی خودتان سرو می‌کند |
| ✎ `web open [--for 15m]` / `web close` / `web disable` | باز‌کردن پنجرهٔ ورود (حداکثر ۶۰ دقیقه؛ در صورت نیاز سرور پنل را اجرا می‌کند)، بستن آن (همهٔ sessionها را پایان می‌دهد و سرور را متوقف می‌کند؛ با پایان پنجره هم خودش متوقف می‌شود)، خاموش‌کردن پنل و حذف هاست nginx آن |
| ✎ `web service install\|restart\|uninstall\|status` | اجرای سرور پنل به‌صورت unit سیستمی `gonix-web`: هنگام بوت شروع می‌شود و `gonix update` آن را روی نسخه‌ی جدید restart می‌کند. `web disable` این unit را حذف می‌کند. بدون آن، سرور را با `gonix web serve` دستی اجرا کنید و بعد از هر update خودتان restart کنید |
| `web status` / `web sessions [kill <user>]` | وضعیت، پایان پنجره و نشست‌های زنده |
| ✎ `web user add\|list\|show\|remove\|enable\|disable\|role\|reset-password\|reset-2fa\|disable-2fa\|recovery` | حساب‌های پنل؛ رمز از prompt یا stdin خوانده می‌شود، نه از آرگومان. ورود دومرحله‌ای (اپ authenticator و کدهای بازیابی) اختیاری است و به‌طور پیش‌فرض خاموش است: با `web user add --2fa` یا بعداً با `reset-2fa` روشن و با `disable-2fa` خاموش می‌شود |
| `check [--no-upstreams]` | Config Check |
| `cert list [--letsencrypt DIR\|none]` | گواهی‌ها و انقضایشان، به‌همراه گواهی‌های certbot |
| ✎ `cert renew <name> [--force]` | تمدید گواهی certbot (مگر موعدش رسیده باشد یا `--force`، رد می‌شود) |
| ✎ `cert wildcard <domain> [--email ADDR] [--renew]` | صدور یا تمدید گواهی wildcard (DNS کلودفلر)؛ توکن API از ورودی استاندارد خوانده می‌شود |
| ✎ `cert delete <name> --yes` | حذف یک پوشهٔ گواهی GoNix (تا وقتی میزبانی از آن استفاده می‌کند رد می‌شود؛ گواهی‌های خود certbot هرگز دست نمی‌خورند) |
| `nginx status\|test\|reload` | کنترل سرویس |

## تاریخچه و جابه‌جایی

| دستور | توضیح |
|---|---|
| `history list [--lines N]` / `history show <commit>` | مرور تاریخچه |
| `history restore <commit> --yes` | برگرداندن یک کامیت |
| `export <file.tar.gz \| ->` | خروجی از همه‌چیزی که گونیکس مدیریت می‌کند |
| ✎ `import <file.tar.gz> [--overwrite --yes]` | ورود یک خروجی |
| ✎ `npm-import --data DIR [--letsencrypt DIR] [--disabled]` | ورود از Nginx Proxy Manager |
| ✎ `adopt (<domain\|file>... \| --all) [--verify-renewal]` | مدیریت فایل‌های هاست دست‌نویس (فقط یک کامنت علامت اضافه می‌شود) |
| ✎ `adopt release <domain>` | کنار گذاشتن مدیریت یک فایل adopt‌شده (محتوایش حفظ می‌شود) |

## ابزارها

| دستور | توضیح |
|---|---|
| `update [--check] [--rollback] [--yes]` | به‌روزرسانی GoNix از آخرین Release در GitHub: بررسی checksum، نگه‌داشتن نسخه‌ی قبلی با نام `gonix.old` و راه‌اندازی دوباره‌ی exporter مانیتورینگ و سرویس پنل `gonix-web` |
| `settings show` | نمایش گزینه‌های به‌روزرسانی و فایل پیکربندی در حال استفاده |
| ✎ `settings set [--update-check=BOOL] [--restart-exporter=BOOL]` | تغییر گزینه‌های به‌روزرسانی (در فایل پیکربندی ذخیره می‌شود و بقیه‌ی فایل دست‌نخورده می‌ماند) |
| `lab status` | نمایش لب (یک Nginx جداگانه و دورریختنی) و انواع میزبان آزمایشی؛ به `GONIX_LAB=1` نیاز دارد |
| ✎ `lab setup [--dir D] [--http-port N] [--https-port N] [--include all\|conf\|multi] [--no-samples] [--yes]` | ساخت یا بازنشانی لب و راه‌اندازی Nginx آن (برای بازنشانی لب موجود `--yes`) |
| ✎ `lab start` / `lab stop` | روشن یا خاموش کردن Nginx لب |
| ✎ `lab add-host <scenario> [domain]` | افزودن یک میزبان آزمایشی دست‌نویس |
| ✎ `lab remove --yes` | خاموش کردن لب و حذف هر چیزی که ساخته است |
| `instances` | فهرست نمونه‌های پیکربندی‌شده‌ی Nginx |
| `skill install [--project \| --dir DIR]` / `skill print` | [Skill عامل هوش مصنوعی]({{< relref "../ai-agents" >}}) |
| `mcp` | سرور MCP روی stdio |
| `--version`، `-v` | چاپ نسخه |
