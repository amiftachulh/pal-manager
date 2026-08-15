package palserver

import (
	"bufio"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"strings"
)

type OptionSettings struct {
	Difficulty                                         string   `pal:"Difficulty"`
	RandomizerType                                     string   `pal:"RandomizerType"`
	RandomizerSeed                                     string   `pal:"RandomizerSeed"`
	IsRandomizerPalLevelRandom                         bool     `pal:"bIsRandomizerPalLevelRandom"`
	DayTimeSpeedRate                                   float64  `pal:"DayTimeSpeedRate"`
	NightTimeSpeedRate                                 float64  `pal:"NightTimeSpeedRate"`
	ExpRate                                            float64  `pal:"ExpRate"`
	PalCaptureRate                                     float64  `pal:"PalCaptureRate"`
	PalSpawnNumRate                                    float64  `pal:"PalSpawnNumRate"`
	PalDamageRateAttack                                float64  `pal:"PalDamageRateAttack"`
	PalDamageRateDefense                               float64  `pal:"PalDamageRateDefense"`
	PlayerDamageRateAttack                             float64  `pal:"PlayerDamageRateAttack"`
	PlayerDamageRateDefense                            float64  `pal:"PlayerDamageRateDefense"`
	PlayerStomachDecreaceRate                          float64  `pal:"PlayerStomachDecreaceRate"`
	PlayerStaminaDecreaceRate                          float64  `pal:"PlayerStaminaDecreaceRate"`
	PlayerAutoHPRegeneRate                             float64  `pal:"PlayerAutoHPRegeneRate"`
	PlayerAutoHpRegeneRateInSleep                      float64  `pal:"PlayerAutoHpRegeneRateInSleep"`
	PalStomachDecreaceRate                             float64  `pal:"PalStomachDecreaceRate"`
	PalStaminaDecreaceRate                             float64  `pal:"PalStaminaDecreaceRate"`
	PalAutoHPRegeneRate                                float64  `pal:"PalAutoHPRegeneRate"`
	PalAutoHpRegeneRateInSleep                         float64  `pal:"PalAutoHpRegeneRateInSleep"`
	BuildObjectHpRate                                  float64  `pal:"BuildObjectHpRate"`
	BuildObjectDamageRate                              float64  `pal:"BuildObjectDamageRate"`
	BuildObjectDeteriorationDamageRate                 float64  `pal:"BuildObjectDeteriorationDamageRate"`
	CollectionDropRate                                 float64  `pal:"CollectionDropRate"`
	CollectionObjectHpRate                             float64  `pal:"CollectionObjectHpRate"`
	CollectionObjectRespawnSpeedRate                   float64  `pal:"CollectionObjectRespawnSpeedRate"`
	EnemyDropItemRate                                  float64  `pal:"EnemyDropItemRate"`
	DeathPenalty                                       string   `pal:"DeathPenalty"`
	EnablePlayerToPlayerDamage                         bool     `pal:"bEnablePlayerToPlayerDamage"`
	EnableFriendlyFire                                 bool     `pal:"bEnableFriendlyFire"`
	EnableInvaderEnemy                                 bool     `pal:"bEnableInvaderEnemy"`
	ActiveUNKO                                         bool     `pal:"bActiveUNKO"`
	EnableAimAssistPad                                 bool     `pal:"bEnableAimAssistPad"`
	EnableAimAssistKeyboard                            bool     `pal:"bEnableAimAssistKeyboard"`
	DropItemMaxNum                                     int64    `pal:"DropItemMaxNum"`
	PhysicsActiveDropItemMaxNum                        int64    `pal:"PhysicsActiveDropItemMaxNum"`
	DropItemMaxNumUNKO                                 int64    `pal:"DropItemMaxNum_UNKO"`
	BaseCampMaxNum                                     int64    `pal:"BaseCampMaxNum"`
	BaseCampWorkerMaxNum                               int64    `pal:"BaseCampWorkerMaxNum"`
	DropItemAliveMaxHours                              float64  `pal:"DropItemAliveMaxHours"`
	AutoResetGuildNoOnlinePlayers                      bool     `pal:"bAutoResetGuildNoOnlinePlayers"`
	AutoResetGuildTimeNoOnlinePlayers                  float64  `pal:"AutoResetGuildTimeNoOnlinePlayers"`
	GuildPlayerMaxNum                                  int64    `pal:"GuildPlayerMaxNum"`
	BaseCampMaxNumInGuild                              int64    `pal:"BaseCampMaxNumInGuild"`
	PalEggDefaultHatchingTime                          float64  `pal:"PalEggDefaultHatchingTime"`
	WorkSpeedRate                                      float64  `pal:"WorkSpeedRate"`
	AutoSaveSpan                                       float64  `pal:"AutoSaveSpan"`
	IsMultiplay                                        bool     `pal:"bIsMultiplay"`
	IsPvP                                              bool     `pal:"bIsPvP"`
	Hardcore                                           bool     `pal:"bHardcore"`
	PalLost                                            bool     `pal:"bPalLost"`
	CharacterRecreateInHardcore                        bool     `pal:"bCharacterRecreateInHardcore"`
	CanPickupOtherGuildDeathPenaltyDrop                bool     `pal:"bCanPickupOtherGuildDeathPenaltyDrop"`
	EnableNonLoginPenalty                              bool     `pal:"bEnableNonLoginPenalty"`
	EnableFastTravel                                   bool     `pal:"bEnableFastTravel"`
	EnableFastTravelOnlyBaseCamp                       bool     `pal:"bEnableFastTravelOnlyBaseCamp"`
	IsStartLocationSelectByMap                         bool     `pal:"bIsStartLocationSelectByMap"`
	ExistPlayerAfterLogout                             bool     `pal:"bExistPlayerAfterLogout"`
	EnableDefenseOtherGuildPlayer                      bool     `pal:"bEnableDefenseOtherGuildPlayer"`
	InvisibleOtherGuildBaseCampAreaFX                  bool     `pal:"bInvisibleOtherGuildBaseCampAreaFX"`
	BuildAreaLimit                                     bool     `pal:"bBuildAreaLimit"`
	ItemWeightRate                                     float64  `pal:"ItemWeightRate"`
	CoopPlayerMaxNum                                   int64    `pal:"CoopPlayerMaxNum"`
	ServerPlayerMaxNum                                 int64    `pal:"ServerPlayerMaxNum"`
	ServerName                                         string   `pal:"ServerName"`
	ServerDescription                                  string   `pal:"ServerDescription"`
	AdminPassword                                      string   `pal:"AdminPassword"`
	ServerPassword                                     string   `pal:"ServerPassword"`
	AllowClientMod                                     bool     `pal:"bAllowClientMod"`
	PublicPort                                         int64    `pal:"PublicPort"`
	PublicIP                                           string   `pal:"PublicIP"`
	RCONEnabled                                        bool     `pal:"RCONEnabled"`
	RCONPort                                           int64    `pal:"RCONPort"`
	Region                                             string   `pal:"Region"`
	UseAuth                                            bool     `pal:"bUseAuth"`
	BanListURL                                         string   `pal:"BanListURL"`
	RESTAPIEnabled                                     bool     `pal:"RESTAPIEnabled"`
	RESTAPIPort                                        int64    `pal:"RESTAPIPort"`
	ShowPlayerList                                     bool     `pal:"bShowPlayerList"`
	ChatPostLimitPerMinute                             int64    `pal:"ChatPostLimitPerMinute"`
	CrossplayPlatforms                                 []string `pal:"CrossplayPlatforms"`
	IsUseBackupSaveData                                bool     `pal:"bIsUseBackupSaveData"`
	LogFormatType                                      string   `pal:"LogFormatType"`
	IsShowJoinLeftMessage                              bool     `pal:"bIsShowJoinLeftMessage"`
	SupplyDropSpan                                     int64    `pal:"SupplyDropSpan"`
	EnablePredatorBossPal                              bool     `pal:"EnablePredatorBossPal"`
	MaxBuildingLimitNum                                int64    `pal:"MaxBuildingLimitNum"`
	ServerReplicatePawnCullDistance                    float64  `pal:"ServerReplicatePawnCullDistance"`
	AllowGlobalPalboxExport                            bool     `pal:"bAllowGlobalPalboxExport"`
	AllowGlobalPalboxImport                            bool     `pal:"bAllowGlobalPalboxImport"`
	EquipmentDurabilityDamageRate                      float64  `pal:"EquipmentDurabilityDamageRate"`
	ItemContainerForceMarkDirtyInterval                float64  `pal:"ItemContainerForceMarkDirtyInterval"`
	PlayerDataPalStorageUpdateCheckTickInterval        float64  `pal:"PlayerDataPalStorageUpdateCheckTickInterval"`
	ItemCorruptionMultiplier                           float64  `pal:"ItemCorruptionMultiplier"`
	MonsterFarmActionSpeedRate                         float64  `pal:"MonsterFarmActionSpeedRate"`
	DenyTechnologyList                                 string   `pal:"DenyTechnologyList"`
	GuildRejoinCooldownMinutes                         int64    `pal:"GuildRejoinCooldownMinutes"`
	AutoTransferMasterCheckIntervalSeconds             float64  `pal:"AutoTransferMasterCheckIntervalSeconds"`
	AutoTransferMasterThresholdDays                    int64    `pal:"AutoTransferMasterThresholdDays"`
	MaxGuildsPerFrame                                  int64    `pal:"MaxGuildsPerFrame"`
	BlockRespawnTime                                   float64  `pal:"BlockRespawnTime"`
	RespawnPenaltyDurationThreshold                    float64  `pal:"RespawnPenaltyDurationThreshold"`
	RespawnPenaltyTimeScale                            float64  `pal:"RespawnPenaltyTimeScale"`
	DisplayPvPItemNumOnWorldMapBaseCamp                bool     `pal:"bDisplayPvPItemNumOnWorldMap_BaseCamp"`
	DisplayPvPItemNumOnWorldMapPlayer                  bool     `pal:"bDisplayPvPItemNumOnWorldMap_Player"`
	AdditionalDropItemWhenPlayerKillingInPvPMode       string   `pal:"AdditionalDropItemWhenPlayerKillingInPvPMode"`
	AdditionalDropItemNumWhenPlayerKillingInPvPMode    int64    `pal:"AdditionalDropItemNumWhenPlayerKillingInPvPMode"`
	EnableAdditionalDropItemWhenPlayerKillingInPvPMode bool     `pal:"bAdditionalDropItemWhenPlayerKillingInPvPMode"`
	EnableVoiceChat                                    bool     `pal:"bEnableVoiceChat"`
	VoiceChatMaxVolumeDistance                         float64  `pal:"VoiceChatMaxVolumeDistance"`
	VoiceChatZeroVolumeDistance                        float64  `pal:"VoiceChatZeroVolumeDistance"`
	AllowEnhanceStatHealth                             bool     `pal:"bAllowEnhanceStat_Health"`
	AllowEnhanceStatAttack                             bool     `pal:"bAllowEnhanceStat_Attack"`
	AllowEnhanceStatStamina                            bool     `pal:"bAllowEnhanceStat_Stamina"`
	AllowEnhanceStatWeight                             bool     `pal:"bAllowEnhanceStat_Weight"`
	AllowEnhanceStatWorkSpeed                          bool     `pal:"bAllowEnhanceStat_WorkSpeed"`
	EnableBuildingPlayerUIdDisplay                     bool     `pal:"bEnableBuildingPlayerUIdDisplay"`
	BuildingNameDisplayCacheTTLSeconds                 int64    `pal:"BuildingNameDisplayCacheTTLSeconds"`
	AllowEnemyCampSpawnNearBaseCamp                    bool     `pal:"bAllowEnemyCampSpawnNearBaseCamp"`
}

// LoadFile reads a PalWorld ini file and returns its OptionSettings
func LoadFile(path string) (*OptionSettings, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	raw, err := findOptionSettingsLine(f)
	if err != nil {
		return nil, err
	}

	fields, err := parseOptionSettings(raw)
	if err != nil {
		return nil, err
	}

	s := &OptionSettings{}
	err = decode(fields, s)
	if err != nil {
		return nil, err
	}
	return s, nil
}

// findOptionSettingsLine scans the file for the OptionSettings=(...) line
// and returns its raw value (the "(...)" part).
func findOptionSettingsLine(f *os.File) (string, error) {
	scanner := bufio.NewScanner(f)
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 1024*1024) // OptionSettings is one very long line

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := splitTopLevel(line, '=')
		if !ok || key != "OptionSettings" {
			continue
		}
		return val, nil
	}
	err := scanner.Err()
	if err != nil {
		return "", fmt.Errorf("scan: %w", err)
	}
	return "", fmt.Errorf("OptionSettings key not found")
}

// splitTopLevel splits "key=value" on the first '=' not inside quotes/parens.
func splitTopLevel(s string, sep byte) (string, string, bool) {
	depth := 0
	inQuote := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '"':
			inQuote = !inQuote
		case !inQuote && c == '(':
			depth++
		case !inQuote && c == ')':
			depth--
		case !inQuote && depth == 0 && c == sep:
			return strings.TrimSpace(s[:i]), strings.TrimSpace(s[i+1:]), true
		}
	}
	return "", "", false
}

// parseOptionSettings parses a value like:
//
//	(Difficulty=None,ExpRate=1.000000,ServerName="My Server",CrossplayPlatforms=(Steam,Xbox))
//
// into a flat map of field name -> raw value string (quotes stripped).
func parseOptionSettings(raw string) (map[string]string, error) {
	raw = strings.TrimSpace(raw)
	if len(raw) < 2 || raw[0] != '(' || raw[len(raw)-1] != ')' {
		return nil, fmt.Errorf("OptionSettings value is not a (...) struct literal")
	}
	inner := raw[1 : len(raw)-1]

	fields := map[string]string{}
	for _, entry := range splitTopLevelList(inner) {
		k, v, ok := splitTopLevel(entry, '=')
		if !ok {
			continue // malformed field, skip rather than fail whole parse
		}
		fields[k] = unquote(v)
	}
	return fields, nil
}

// splitTopLevelList splits a comma list respecting quotes and nested parens,
// e.g. `Steam,Xbox,PS5,Mac` or `A=1,B="x,y",C=(1,2,3)`.
func splitTopLevelList(s string) []string {
	var out []string
	depth := 0
	inQuote := false
	start := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '"':
			inQuote = !inQuote
		case !inQuote && c == '(':
			depth++
		case !inQuote && c == ')':
			depth--
		case !inQuote && depth == 0 && c == ',':
			out = append(out, strings.TrimSpace(s[start:i]))
			start = i + 1
		}
	}
	if start < len(s) {
		out = append(out, strings.TrimSpace(s[start:]))
	}
	return out
}

func unquote(v string) string {
	if len(v) >= 2 && v[0] == '"' && v[len(v)-1] == '"' {
		return v[1 : len(v)-1]
	}
	return v
}

// decode populates dst (pointer to struct) from a flat field map using
// `pal:"KeyName"` struct tags. Supported field types: bool, string, all
// int/uint sizes, float32/float64, and []string.
func decode(fields map[string]string, dst any) error {
	rv := reflect.ValueOf(dst)
	if rv.Kind() != reflect.Pointer || rv.Elem().Kind() != reflect.Struct {
		return fmt.Errorf("decode: dst must be a pointer to struct, got %T", dst)
	}
	sv := rv.Elem()
	st := sv.Type()

	for i := 0; i < st.NumField(); i++ {
		sf := st.Field(i)
		tag := sf.Tag.Get("pal")
		if tag == "-" {
			continue
		}
		key := tag
		if key == "" {
			key = sf.Name
		}
		raw, ok := fields[key]
		if !ok {
			continue // no matching ini field, leave zero value
		}
		fv := sv.Field(i)
		if !fv.CanSet() {
			continue
		}
		err := setField(fv, raw, key)
		if err != nil {
			return err
		}
	}
	return nil
}

// UpdateSettings writes s back into the ini file at path, updating only the
// OptionSettings=(...) line. Every other line — comments, section headers,
// other keys — is left byte-for-byte untouched. Field order inside
// OptionSettings is preserved exactly as it was in the original file, and
// each field's original quoting style (quoted string vs bare identifier) is
// kept even if the value changed. Any key present in the file but not
// mapped to a struct field (via `pal:"..."`) is carried over unchanged, so
// nothing is silently dropped.
func UpdateSettings(path string, s *OptionSettings) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	lines := strings.Split(string(data), "\n")

	lineIdx := -1
	var order []string
	var quoted map[string]bool
	var original map[string]string

	for i, line := range lines {
		key, val, ok := splitTopLevel(strings.TrimSpace(line), '=')
		if !ok || key != "OptionSettings" {
			continue
		}
		order, quoted, original, err = parseOptionSettingsMeta(val)
		if err != nil {
			return err
		}
		lineIdx = i
		break
	}
	if lineIdx == -1 {
		return fmt.Errorf("OptionSettings key not found in %s", path)
	}

	indent := lines[lineIdx][:len(lines[lineIdx])-len(strings.TrimLeft(lines[lineIdx], " \t"))]
	lines[lineIdx] = indent + "OptionSettings=" + encodeOptionSettings(s, order, quoted, original)

	err = os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0644)
	if err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

// parseOptionSettingsMeta is like parseOptionSettings but additionally
// tracks field order and whether each value was originally quoted, so
// UpdateFile can reproduce the same layout on write.
func parseOptionSettingsMeta(raw string) (order []string, quoted map[string]bool, original map[string]string, err error) {
	raw = strings.TrimSpace(raw)
	if len(raw) < 2 || raw[0] != '(' || raw[len(raw)-1] != ')' {
		return nil, nil, nil, fmt.Errorf("OptionSettings value is not a (...) struct literal")
	}
	inner := raw[1 : len(raw)-1]

	quoted = map[string]bool{}
	original = map[string]string{}
	for _, entry := range splitTopLevelList(inner) {
		k, v, ok := splitTopLevel(entry, '=')
		if !ok {
			continue
		}
		order = append(order, k)
		quoted[k] = len(v) >= 2 && v[0] == '"' && v[len(v)-1] == '"'
		original[k] = v
	}
	return order, quoted, original, nil
}

// encodeOptionSettings rebuilds the "(k=v,k=v,...)" blob in the given field
// order. Keys with a matching struct field (via `pal:"..."` tag) are
// formatted from the struct's current value; keys with no matching field
// are copied through from their original raw value unchanged.
func encodeOptionSettings(s *OptionSettings, order []string, quoted map[string]bool, original map[string]string) string {
	tagToField := map[string]reflect.Value{}
	rv := reflect.ValueOf(*s)
	rt := rv.Type()
	for i := 0; i < rt.NumField(); i++ {
		tag := rt.Field(i).Tag.Get("pal")
		if tag == "" || tag == "-" {
			continue
		}
		tagToField[tag] = rv.Field(i)
	}

	parts := make([]string, 0, len(order))
	for _, key := range order {
		fv, ok := tagToField[key]
		if !ok {
			parts = append(parts, key+"="+original[key]) // unmapped key: pass through
			continue
		}
		parts = append(parts, key+"="+formatField(fv, quoted[key]))
	}
	return "(" + strings.Join(parts, ",") + ")"
}

func formatField(fv reflect.Value, quotedStr bool) string {
	switch fv.Kind() {
	case reflect.Bool:
		if fv.Bool() {
			return "True"
		}
		return "False"
	case reflect.String:
		v := fv.String()
		if quotedStr {
			return `"` + v + `"`
		}
		return v
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(fv.Int(), 10)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return strconv.FormatUint(fv.Uint(), 10)
	case reflect.Float32, reflect.Float64:
		return strconv.FormatFloat(fv.Float(), 'f', 6, 64)
	case reflect.Slice:
		items := fv.Interface().([]string)
		return "(" + strings.Join(items, ",") + ")"
	default:
		return ""
	}
}

func setField(fv reflect.Value, raw, key string) error {
	switch fv.Kind() {
	case reflect.Bool:
		b, err := strconv.ParseBool(raw)
		if err != nil {
			return fmt.Errorf("field %q: bad bool %q: %w", key, raw, err)
		}
		fv.SetBool(b)
	case reflect.String:
		fv.SetString(raw)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		n, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return fmt.Errorf("field %q: bad int %q: %w", key, raw, err)
		}
		fv.SetInt(n)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		n, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			return fmt.Errorf("field %q: bad uint %q: %w", key, raw, err)
		}
		fv.SetUint(n)
	case reflect.Float32, reflect.Float64:
		f, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			return fmt.Errorf("field %q: bad float %q: %w", key, raw, err)
		}
		fv.SetFloat(f)
	case reflect.Slice:
		if fv.Type().Elem().Kind() != reflect.String {
			return fmt.Errorf("field %q: unsupported slice elem type %s", key, fv.Type().Elem())
		}
		v := strings.TrimSpace(raw)
		if len(v) >= 2 && v[0] == '(' && v[len(v)-1] == ')' {
			v = v[1 : len(v)-1]
		}
		fv.Set(reflect.ValueOf(splitTopLevelList(v)))
	default:
		return fmt.Errorf("field %q: unsupported kind %s", key, fv.Kind())
	}
	return nil
}
