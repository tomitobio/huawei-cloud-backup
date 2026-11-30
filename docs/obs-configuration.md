# Huawei Cloud OBS configuration

## Repository location

```
obs://<endpoint>[:port]/<bucket>/<prefix>
```

Example (initial target environment):

```
obs://obs.la-south-2.myhuaweicloud.com/demos-tobio/obs_bckp
```

- **endpoint** — `obs.<region>.myhuaweicloud.com` (region derived automatically;
  supply the region explicitly only for private/custom endpoints).
- **bucket** — e.g. `demos-tobio`. The bucket must exist in the region.
- **prefix** — e.g. `obs_bckp`. All repository objects live under this prefix.

### Addressing style (critical)

Huawei OBS **requires virtual-hosted-style** addressing:

```
https://demos-tobio.obs.la-south-2.myhuaweicloud.com/obs_bckp/...
```

Path-style (`https://obs.la-south-2.myhuaweicloud.com/demos-tobio/obs_bckp/...`)
is rejected by OBS with:

> `Virtual host domain is required while accessing a specific bucket.`

The `obs://` scheme forces virtual-hosted style (`minio.BucketLookupDNS`).
Endpoints ending in `.myhuaweicloud.com` also get this automatically through the
provider profile, even when configured as a plain `s3://` target.

## Credentials

- Static **Access Key / Secret Key** (S3 Signature V4) — supported now.
- Environment for the agent CLI:
  `HCB_OBS_ACCESS_KEY`, `HCB_OBS_SECRET_KEY`.
- Console storage targets (planned) will hold the credentials encrypted at rest.

## HTTPS

HTTPS is the default and is expected in production. A plain-HTTP escape hatch
(`?tls=false`) exists only for local testing.

## Immutability (WORM / Object Lock)

For ransomware-resistant backups:

1. Create the bucket with **versioning + Object Lock (WORM)** enabled.
2. Set a default retention in **compliance** mode.
3. The engine writes new objects with a retention period; it can only extend,
   never shorten, an existing lock.

> OBS WORM availability and semantics vary by region/tier and are **not yet
> validated** against a real bucket. Until then, immutability is documented as
> planned, not guaranteed.

## Lifecycle

Deleting a locked object only adds a delete marker. Configure an OBS lifecycle
rule to expire noncurrent versions so space is reclaimed after locks end.

## Validation procedure (real OBS)

The unit tests validate **request shaping** only. Real compatibility requires:

1. Create bucket `demos-tobio` in `la-south-2` (HTTPS, versioning on).
2. Provide `HCB_OBS_ACCESS_KEY` / `HCB_OBS_SECRET_KEY` with the permissions in
   [iam-permissions.md](iam-permissions.md).
3. Run:
   ```sh
   ./hcb-agent init   --repo "obs://obs.la-south-2.myhuaweicloud.com/demos-tobio/obs_bckp"
   ./hcb-agent backup --repo "obs://obs.la-south-2.myhuaweicloud.com/demos-tobio/obs_bckp" /etc
   ./hcb-agent snapshots --repo "obs://obs.la-south-2.myhuaweicloud.com/demos-tobio/obs_bckp"
   ./hcb-agent check  --repo "obs://obs.la-south-2.myhuaweicloud.com/demos-tobio/obs_bckp" --read-data
   ./hcb-agent restore --repo "obs://obs.la-south-2.myhuaweicloud.com/demos-tobio/obs_bckp" --target /tmp/restore latest
   ```
4. Confirm in OBS access logs that requests are virtual-hosted and HTTPS.
5. Report the result. **Do not treat OBS as supported until this passes.**

## Known limitations

- **Real-bucket validation pending** (no credentials in CI). Only request
  shaping is unit-tested.
- **Streaming uploads:** the S3 client sends AWS chunked-signed payloads
  (`STREAMING-AWS4-HMAC-SHA256-PAYLOAD`). OBS support for this must be confirmed
  during validation; if unsupported, uploads need a non-streaming path.
- **Single-PUT objects ≤ 5 GiB** (multipart is disabled by design; packs are
  ~16–24 MiB, so this is not currently a problem).
- **Object Lock / WORM** semantics unverified on OBS.
- **Point-in-time (`--as-of`) views** depend on OBS version listing behavior,
  unverified.
- **Bucket names with dots** can break virtual-hosted TLS; use dot-free names.
- Console-level OBS target configuration is not yet wired into the UI.
