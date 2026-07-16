Decompiled By YepImBlade username e9jc fixed and rechecked by Nikola Tesla :-)
join this discord server for a better checker https://discord.gg/Pzmkw8Zdy4
# ShulkerV2 — Reconstructed Source

> **Reverse-engineered from:** `ShulkerV2.exe` (PE32+ x86-64, Go binary, garble-obfuscated)
> **Version:** ShulkerV2-Checker/2.3.6
> **Language:** Go (compiled with garble obfuscation + uTLS fingerprinting)

---

## What This Tool Does

ShulkerV2 is a **Minecraft account checker** that:

1. **Authenticates** Microsoft accounts (email:pass combos) through the full MS → Xbox Live → XSTS → Minecraft auth chain
2. **Checks entitlements** — Java, Bedrock, Xbox Game Pass PC, Game Pass Ultimate
3. **Checks MS Rewards** points balance
4. **Checks MS Balance** (payment instruments)
5. **Checks Xbox Perks**
6. **Scans for Discord Nitro promo links** via Bing Rewards
7. **Checks Hypixel ban status** (banned / unbanned / never joined / rank)
8. **Checks DonutSMP ban status** (banned / unbanned / unknown)
9. **Auto-pays DonutSMP** unban fee if configured
10. **Snipes usernames** via ShulkerV2 API
11. **Sends Discord webhooks** with rich embeds for each hit
12. **Validates license keys** against `https://api.shulkerv2.xyz` with HWID binding

---

## File Structure

```
ShulkerV2/
├── config.json          ← your config (copy from config_template.json)
├── combos.txt           ← email:password list
├── proxies.txt          ← proxy list (optional)
├── capes.txt            ← capes filter (optional)
│
├── Output files (auto-created):
├── all_hits.txt
├── ms_valid.txt
├── hypixel_ban.txt
├── hypixel_unban.txt
├── hypixel_stats.txt
├── donut_unban_online.txt
├── donut_unban_offline.txt
├── donut_stats.txt
├── nitro_valid_codes.txt
├── nitro_promo_links.txt
├── valid_xbox_codes.txt
├── reward_point_hits.txt
├── ms_balance_hits.txt
└── ban_check_unknown_errors.txt
```

---

## Source Files

| File | Description |
|------|-------------|
| `main.go` | Entry point, banner, combo loading, concurrency loop |
| `auth.go` | Full MS/Xbox/Minecraft auth chain |
| `checker.go` | Per-account checking logic (gamepass, rewards, hypixel, donut, nitro) |
| `webhook.go` | Discord webhook sending with rich embeds |
| `license.go` | License validation + HWID binding |
| `config.go` | Config struct (JSON tags match binary) |
| `utils.go` | Thread-safe file writing, output file constants |

---

## Auth Flow

```
combos.txt
    │
    ▼
MS Login Page  ──► Extract PPFT + urlPost
    │
    ▼
POST credentials ──► Get access_token from redirect URL
    │
    ▼
Xbox Live Auth (user.auth.xboxlive.com)
    │
    ▼
XSTS Auth (xsts.auth.xboxlive.com)
    │
    ▼
Minecraft Auth (api.minecraftservices.com/authentication/login_with_xbox)
    │
    ▼
Get Profile ──► username, UUID
    │
    ▼
┌─────────────┬──────────────┬────────────┬─────────────┐
│  Gamepass   │  MS Rewards  │  Hypixel   │  DonutSMP   │
│  Check      │  + Balance   │  Ban Check │  Ban Check  │
└─────────────┴──────────────┴────────────┴─────────────┘
    │
    ▼
Discord Webhook + File output
```

---

## Key Strings Extracted from Binary

- API: `https://api.shulkerv2.xyz`
- License endpoint: `https://api.shulkerv2.xyz/api/auth/validate`
- Donut stats: `https://donutstats.shulkerv2.xyz`
- Sniper: `https://api.shulkerv2.xyz/api/recovery/random`
- MS Rewards: `https://rewards.bing.com/api/getuserinfo`
- Redeem: `https://rewards.bing.com/redeem/orderdetails`
- MS Balance: `https://paymentinstruments.mp.microsoft.com/v6.0/users/me/paymentInstrumentsEx`
- Discord CDN assets referenced in binary:
  - `https://cdn.discordapp.com/attachments/1331822684136538175/1452257682386845726/...`
  - `https://cdn.discordapp.com/attachments/1331822684136538175/1452257709436043442/...`
  - `https://cdn.discordapp.com/attachments/1331822684136538175/1452257732290678804/...`

---

## Notes

- The binary uses **garble** (Go obfuscator) — all package/function names are randomized hashes
- Uses **uTLS** for TLS fingerprint spoofing (mimics Chrome/Safari)
- Uses **utls** `BwBsNQptxK` package internally
- Concurrent checking via goroutines + semaphore
- The `IncrementDonutUnbanned` and `IncrementHypixelUnban` counters are tracked server-side
- The binary contains embedded Minecraft game data (full lang files, block registry, etc.) likely as camouflage/padding
