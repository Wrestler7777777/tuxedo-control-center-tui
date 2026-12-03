package models

// Go structs mirroring the TypeScript models in src/common/models/.
// JSON tags match the daemon's JSON.stringify output (camelCase) exactly.

// Profile is the TccProfile model (src/common/models/TccProfile.ts).
type Profile struct {
	ID                  string             `json:"id"`
	Name               string             `json:"name"`
	Description        string             `json:"description"`
	Display            ProfileDisplay     `json:"display"`
	CPU                ProfileCPU         `json:"cpu"`
	Webcam             ProfileWebCam      `json:"webcam"`
	Fan                ProfileFanControl  `json:"fan"`
	ODMProfile         ODMProfile         `json:"odmProfile"`
	ODMPowerLimits     ODMPowerLimits     `json:"odmPowerLimits"`
	NVIDIAPowerCTRL    NVIDIAPowerCtrl    `json:"nvidiaPowerCTRLProfile"`
}

type ProfileDisplay struct {
	Brightness   float64 `json:"brightness"`
	UseBrightness bool  `json:"useBrightness"`
	RefreshRate  float64 `json:"refreshRate"`
	UseRefRate   bool   `json:"useRefRate"`
	XResolution  int    `json:"xResolution"`
	YResolution  int    `json:"yResolution"`
	UseResolution bool  `json:"useResolution"`
}

// ScalingMaxFrequency is `number | FrequencyConfig` in TS (FrequencyConfig = -1).
// nil means unset; a non-nil -1 means "reduced" (FrequencyConfig.ReducedFrequency).
type ProfileCPU struct {
	OnlineCores                   int      `json:"onlineCores"`
	UseMaxPerfGov                bool      `json:"useMaxPerfGov"`
	ScalingMinFrequency          float64   `json:"scalingMinFrequency"`
	ScalingMaxFrequency          *float64  `json:"scalingMaxFrequency"`
	Governor                     string    `json:"governor"`
	EnergyPerformancePreference  string    `json:"energyPerformancePreference"`
	NoTurbo                      bool      `json:"noTurbo"`
}

type ProfileWebCam struct {
	Status  bool `json:"status"`
	UseStatus bool `json:"useStatus"`
}

type ProfileFanControl struct {
	UseControl    bool        `json:"useControl"`
	FanProfile    string      `json:"fanProfile"`
	MinimumFanspeed float64   `json:"minimumFanspeed"`
	MaximumFanspeed float64   `json:"maximumFanspeed"`
	OffsetFanspeed  float64   `json:"offsetFanspeed"`
	CustomFanCurve  FanProfile `json:"customFanCurve"`
}

type ODMProfile struct {
	Name string `json:"name"`
}

type ODMPowerLimits struct {
	TdpValues []float64 `json:"tdpValues"`
}

type NVIDIAPowerCtrl struct {
	CTGPOffset float64 `json:"cTGPOffset"`
}

type FanProfile struct {
	Name     string       `json:"name,omitempty"`
	TableCPU []FanTableEntry `json:"tableCPU,omitempty"`
	TableGPU []FanTableEntry `json:"tableGPU,omitempty"`
}

type FanTableEntry struct {
	Temp  float64 `json:"temp"`
	Speed float64 `json:"speed"`
}

// IDisplayFreqRes (src/common/models/DisplayFreqRes.ts).
type DisplayFreqRes struct {
	DisplayName string       `json:"displayName"`
	ActiveMode  DisplayMode  `json:"activeMode"`
	DisplayModes []DisplayMode `json:"displayModes"`
}

type DisplayMode struct {
	RefreshRates []float64 `json:"refreshRates"`
	XResolution  int       `json:"xResolution"`
	YResolution  int       `json:"yResolution"`
}

// IDBusFanData (src/common/models/IFanData.ts).
type FanData struct {
	CPU  FanEntry `json:"cpu"`
	GPU1 FanEntry `json:"gpu1"`
	GPU2 FanEntry `json:"gpu2"`
}

type FanEntry struct {
	Speed TimeData `json:"speed"`
	Temp  TimeData `json:"temp"`
}

type TimeData struct {
	Timestamp TimestampVariant `json:"timestamp"`
	Data      float64         `json:"data"`
}

type TimestampVariant struct {
	Signature string `json:"signature"`
	Value     int64  `json:"value"`
}

// IiGpuInfo / IdGpuInfo (src/common/models/TccGpuValues.ts).
type IGpuInfo struct {
	Temp          float64 `json:"temp"`
	CoreFrequency float64 `json:"coreFrequency"`
	MaxCoreFrequency float64 `json:"maxCoreFrequency"`
	PowerDraw     float64 `json:"powerDraw"`
	Vendor        string  `json:"vendor"`
}

type DGpuInfo struct {
	CoreFrequency      float64 `json:"coreFrequency"`
	MaxCoreFrequency   float64 `json:"maxCoreFrequency"`
	PowerDraw          float64 `json:"powerDraw"`
	MaxPowerLimit      float64 `json:"maxPowerLimit"`
	EnforcedPowerLimit float64 `json:"enforcedPowerLimit"`
	D0MetricsUsage     *bool   `json:"d0MetricsUsage,omitempty"`
}

// ICpuPower (src/common/models/TccPowerSettings.ts).
type CpuPower struct {
	PowerDraw    float64 `json:"powerDraw"`
	MaxPowerLimit *float64 `json:"maxPowerLimit,omitempty"`
}

// KeyboardCapabilitiesInterface / LightbarCapabilitiesInterface / state interfaces.
type KeyboardCapabilities struct {
	Modes        []int    `json:"modes,omitempty"`
	Zones         int      `json:"zones"`
	MaxBrightness float64  `json:"maxBrightness"`
	MaxRed        *float64 `json:"maxRed,omitempty"`
	MaxGreen      *float64 `json:"maxGreen,omitempty"`
	MaxBlue       *float64 `json:"maxBlue,omitempty"`
}

type LightbarCapabilities struct {
	MaxBrightness float64 `json:"maxBrightness"`
	MaxRed        float64 `json:"maxRed"`
	MaxGreen      float64 `json:"maxGreen"`
	MaxBlue       float64 `json:"maxBlue"`
}

type KeyboardState struct {
	Mode       int     `json:"mode"`
	Brightness float64 `json:"brightness"`
	Red        float64 `json:"red"`
	Green      float64 `json:"green"`
	Blue       float64 `json:"blue"`
}

type LightbarState struct {
	Brightness float64 `json:"brightness"`
	Red        float64 `json:"red"`
	Green      float64 `json:"green"`
	Blue       float64 `json:"blue"`
}

// ITccSettings (src/common/models/TccSettings.ts).
type Settings struct {
	Fahrenheit                 bool             `json:"fahrenheit"`
	StateMap                   StateMap         `json:"stateMap"`
	ShutdownTime               *string          `json:"shutdownTime"`
	CPUSettingsEnabled         bool             `json:"cpuSettingsEnabled"`
	FanControlEnabled          bool             `json:"fanControlEnabled"`
	KeyboardBacklightEnabled   bool             `json:"keyboardBacklightControlEnabled"`
	Ycbcr420Workaround         []any            `json:"ycbcr420Workaround"`
	ChargingProfile            *string          `json:"chargingProfile"`
	ChargingPriority           *string          `json:"chargingPriority"`
	KeyboardBacklightStates    []KeyboardState  `json:"keyboardBacklightStates,omitempty"`
	KeyboardStates             []KeyboardState  `json:"keyboardStates"`
	LightbarStates             *LightbarState   `json:"lightbarStates"`
}

type StateMap struct {
	PowerAC  string `json:"power_ac"`
	PowerBAT string `json:"power_bat"`
}

// SystemProfile / ChargeType string enums.
type SystemProfile string

const (
	ProfileEnergySave   SystemProfile = "ENERGYSAVE"
	ProfileSilent       SystemProfile = "SILENT"
	ProfileMaxPerf      SystemProfile = "MAXPERFORMACE"
	ProfileEntertainment SystemProfile = "ENTERTAINMENT"
)

type ChargeType string

const (
	ChargeTypeUnknown       ChargeType = "Unknown"
	ChargeTypeNotAvailable  ChargeType = "N/A"
	ChargeTypeTrickle        ChargeType = "Trickle"
	ChargeTypeFast           ChargeType = "Fast"
	ChargeTypeStandard       ChargeType = "Standard"
	ChargeTypeAdaptive       ChargeType = "Adaptive"
	ChargeTypeCustom         ChargeType = "Custom"
	ChargeTypeLongLife       ChargeType = "LongLife"
	ChargeTypeBypass         ChargeType = "Bypass"
)
