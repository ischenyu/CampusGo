# 可选数据文件目录

以下文件为可选能力所需，未提供时服务仍可正常启动，相关接口会返回明确错误。

## GeoIP

将 MaxMind 的 `GeoLite2-City.mmdb` 放到本目录：

```
data/GeoLite2-City.mmdb
```

并在 `config/local.yml` 中确认：

```yaml
data:
  geoip:
    mmdb_path: ./data/GeoLite2-City.mmdb
```

对应接口：`GET /v1/tools/ip?ip=1.1.1.1`。

## S3 / 对象存储

随机图片接口依赖 S3 兼容存储配置（`data.s3.*`），详细配置见项目根目录 `docs/APIGO_MIGRATION.md`。
