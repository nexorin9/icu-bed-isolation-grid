package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
)

// SamplePatients 示例患者数据结构
type SamplePatients struct {
	Patients []SamplePatient `json:"patients"`
	Metadata struct {
		Description string `json:"description"`
		Version     string `json:"version"`
		CreatedAt   string `json:"createdAt"`
		Author      string `json:"author"`
	} `json:"metadata"`
}

// SamplePatient 示例患者
type SamplePatient struct {
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	Gender          string   `json:"gender"`
	Age             int      `json:"age"`
	InfectionStatus string   `json:"infectionStatus"`
	InfectionTypes  []string `json:"infectionTypes"`
	ImmuneStatus    string   `json:"immuneStatus"`
	IsolationLevel  int      `json:"isolationLevel"`
	Notes           string   `json:"notes"`
}

// SampleBeds 示例床位数据结构
type SampleBeds struct {
	GridConfig struct {
		Rows       int      `json:"rows"`
		Cols       int      `json:"cols"`
		ZoneLabels []string `json:"zoneLabels"`
	} `json:"gridConfig"`
	Beds []SampleBed `json:"beds"`
	InitialAssignments []struct {
		BedID     string `json:"bedId"`
		PatientID string `json:"patientId"`
	} `json:"initialAssignments"`
	Metadata struct {
		Description    string `json:"description"`
		Version        string `json:"version"`
		CreatedAt      string `json:"createdAt"`
		Author         string `json:"author"`
		TotalBeds      int    `json:"totalBeds"`
		OccupiedBeds   int    `json:"occupiedBeds"`
		EmptyBeds      int    `json:"emptyBeds"`
		CleaningBeds   int    `json:"cleaningBeds"`
		ReservedBeds   int    `json:"reservedBeds"`
		BlockedBeds    int    `json:"blockedBeds"`
	} `json:"metadata"`
}

// SampleBed 示例床位
type SampleBed struct {
	ID     string `json:"id"`
	Row    int    `json:"row"`
	Col    int    `json:"col"`
	Status string `json:"status"`
	Zone   string `json:"zone"`
	Notes  string `json:"notes"`
}

// Scenario 培训场景结构
type Scenario struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Difficulty  string `json:"difficulty"`
	GridConfig  struct {
		Rows       int      `json:"rows"`
		Cols       int      `json:"cols"`
		ZoneLabels []string `json:"zoneLabels"`
	} `json:"gridConfig"`
	Patients    []SamplePatient `json:"patients"`
	Assignments []struct {
		PatientID string `json:"patientId"`
		BedID     string `json:"bedId"`
	} `json:"assignments"`
	Objectives []struct {
		ID          string `json:"id"`
		Description string `json:"description"`
		Type        string `json:"type"`
		Target      string `json:"target"`
		Points      int    `json:"points"`
		Optional    bool   `json:"optional"`
	} `json:"objectives"`
	TimeLimit int `json:"timeLimit"`
	Metadata  struct {
		Author  string   `json:"author"`
		Version string   `json:"version"`
		Tags    []string `json:"tags"`
	} `json:"metadata"`
}

func main() {
	// 命令行参数
	dataDir := flag.String("dir", "data", "数据目录路径")
	output := flag.String("output", "", "输出文件路径（可选，用于生成 API 请求体）")
	list := flag.Bool("list", false, "列出所有可用的示例数据")
	validate := flag.Bool("validate", false, "验证数据文件格式")
	flag.Parse()

	// 列出数据
	if *list {
		listDataFiles(*dataDir)
		return
	}

	// 验证数据
	if *validate {
		validateDataFiles(*dataDir)
		return
	}

	// 加载并输出数据
	if *output != "" {
		generateAPIRequest(*dataDir, *output)
		return
	}

	// 默认：显示帮助信息
	fmt.Println("ICU 床位隔离战棋格 - 示例数据加载工具")
	fmt.Println("")
	fmt.Println("用法:")
	fmt.Println("  go run scripts/load_sample_data.go -list           列出所有示例数据")
	fmt.Println("  go run scripts/load_sample_data.go -validate       验证数据文件格式")
	fmt.Println("  go run scripts/load_sample_data.go -output <file>  生成 API 请求体")
	fmt.Println("")
	fmt.Println("示例数据文件:")
	fmt.Println("  data/sample_patients.json  - 示例患者数据（10 位患者）")
	fmt.Println("  data/sample_beds.json      - 示例床位配置（6x8 网格）")
	fmt.Println("  data/rules.json            - 隔离规则定义（8 条规则）")
	fmt.Println("  data/scenarios/basic.json  - 基础培训场景")
	fmt.Println("  data/scenarios/medium.json - 中级培训场景")
	fmt.Println("  data/scenarios/advanced.json - 高级培训场景")
}

func listDataFiles(dataDir string) {
	fmt.Println("=== 示例数据文件列表 ===")
	fmt.Println("")

	// 患者数据
	patientsFile := filepath.Join(dataDir, "sample_patients.json")
	if data, err := loadPatients(patientsFile); err == nil {
		fmt.Printf("📄 sample_patients.json\n")
		fmt.Printf("   描述: %s\n", data.Metadata.Description)
		fmt.Printf("   患者数: %d\n", len(data.Patients))
		fmt.Println("")
	}

	// 床位数据
	bedsFile := filepath.Join(dataDir, "sample_beds.json")
	if data, err := loadBeds(bedsFile); err == nil {
		fmt.Printf("📄 sample_beds.json\n")
		fmt.Printf("   描述: %s\n", data.Metadata.Description)
		fmt.Printf("   网格: %dx%d (%d 床位)\n", data.GridConfig.Rows, data.GridConfig.Cols, data.Metadata.TotalBeds)
		fmt.Printf("   状态: 已占用 %d, 空闲 %d, 清洁中 %d, 预留 %d, 封锁 %d\n",
			data.Metadata.OccupiedBeds, data.Metadata.EmptyBeds,
			data.Metadata.CleaningBeds, data.Metadata.ReservedBeds, data.Metadata.BlockedBeds)
		fmt.Println("")
	}

	// 规则数据
	rulesFile := filepath.Join(dataDir, "rules.json")
	if data, err := os.ReadFile(rulesFile); err == nil {
		var rules struct {
			Rules []struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			} `json:"rules"`
		}
		if err := json.Unmarshal(data, &rules); err == nil {
			fmt.Printf("📄 rules.json\n")
			fmt.Printf("   规则数: %d\n", len(rules.Rules))
			for _, r := range rules.Rules {
				fmt.Printf("   - %s: %s\n", r.ID, r.Name)
			}
			fmt.Println("")
		}
	}

	// 场景数据
	scenariosDir := filepath.Join(dataDir, "scenarios")
	scenarioFiles := []string{"basic.json", "medium.json", "advanced.json"}
	for _, sf := range scenarioFiles {
		path := filepath.Join(scenariosDir, sf)
		if data, err := loadScenario(path); err == nil {
			fmt.Printf("📄 scenarios/%s\n", sf)
			fmt.Printf("   名称: %s\n", data.Name)
			fmt.Printf("   难度: %s\n", data.Difficulty)
			fmt.Printf("   网格: %dx%d\n", data.GridConfig.Rows, data.GridConfig.Cols)
			fmt.Printf("   患者数: %d\n", len(data.Patients))
			fmt.Printf("   目标数: %d\n", len(data.Objectives))
			fmt.Println("")
		}
	}
}

func validateDataFiles(dataDir string) {
	fmt.Println("=== 验证数据文件格式 ===")
	fmt.Println("")

	allValid := true

	// 验证患者数据
	patientsFile := filepath.Join(dataDir, "sample_patients.json")
	if _, err := loadPatients(patientsFile); err != nil {
		fmt.Printf("❌ sample_patients.json: %v\n", err)
		allValid = false
	} else {
		fmt.Printf("✅ sample_patients.json: 格式正确\n")
	}

	// 验证床位数据
	bedsFile := filepath.Join(dataDir, "sample_beds.json")
	if _, err := loadBeds(bedsFile); err != nil {
		fmt.Printf("❌ sample_beds.json: %v\n", err)
		allValid = false
	} else {
		fmt.Printf("✅ sample_beds.json: 格式正确\n")
	}

	// 验证规则数据
	rulesFile := filepath.Join(dataDir, "rules.json")
	if data, err := os.ReadFile(rulesFile); err != nil {
		fmt.Printf("❌ rules.json: %v\n", err)
		allValid = false
	} else {
		var rules struct {
			Rules []struct{} `json:"rules"`
		}
		if err := json.Unmarshal(data, &rules); err != nil {
			fmt.Printf("❌ rules.json: %v\n", err)
			allValid = false
		} else {
			fmt.Printf("✅ rules.json: 格式正确\n")
		}
	}

	// 验证场景数据
	scenariosDir := filepath.Join(dataDir, "scenarios")
	scenarioFiles := []string{"basic.json", "medium.json", "advanced.json"}
	for _, sf := range scenarioFiles {
		path := filepath.Join(scenariosDir, sf)
		if _, err := loadScenario(path); err != nil {
			fmt.Printf("❌ scenarios/%s: %v\n", sf, err)
			allValid = false
		} else {
			fmt.Printf("✅ scenarios/%s: 格式正确\n", sf)
		}
	}

	fmt.Println("")
	if allValid {
		fmt.Println("✅ 所有数据文件格式正确")
	} else {
		fmt.Println("❌ 部分数据文件格式错误")
		os.Exit(1)
	}
}

func generateAPIRequest(dataDir string, outputFile string) {
	// 加载所有数据
	patients, _ := loadPatients(filepath.Join(dataDir, "sample_patients.json"))
	beds, _ := loadBeds(filepath.Join(dataDir, "sample_beds.json"))

	// 生成 API 请求体
	request := map[string]interface{}{
		"gridConfig": beds.GridConfig,
		"patients":   patients.Patients,
		"beds":       beds.Beds,
		"assignments": beds.InitialAssignments,
	}

	data, err := json.MarshalIndent(request, "", "  ")
	if err != nil {
		log.Fatalf("生成 JSON 失败: %v", err)
	}

	if err := os.WriteFile(outputFile, data, 0644); err != nil {
		log.Fatalf("写入文件失败: %v", err)
	}

	fmt.Printf("✅ API 请求体已生成: %s\n", outputFile)
}

func loadPatients(path string) (*SamplePatients, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var patients SamplePatients
	if err := json.Unmarshal(data, &patients); err != nil {
		return nil, err
	}

	return &patients, nil
}

func loadBeds(path string) (*SampleBeds, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var beds SampleBeds
	if err := json.Unmarshal(data, &beds); err != nil {
		return nil, err
	}

	return &beds, nil
}

func loadScenario(path string) (*Scenario, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var scenario Scenario
	if err := json.Unmarshal(data, &scenario); err != nil {
		return nil, err
	}

	return &scenario, nil
}