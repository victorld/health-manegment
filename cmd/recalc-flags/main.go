package main

import (
	"flag"
	"fmt"
	"log"
	"strings"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"health-manegment/internal/model"
	"health-manegment/internal/service"
)

// 维护命令：按后端统一规则重算历史体检结果的异常标记（仅处理未判定行与乙肝表面抗体行）
func main() {
	dbPath := flag.String("db", "./data/health.db", "数据库路径")
	dryRun := flag.Bool("dry-run", false, "仅输出变更，不写入数据库")
	flag.Parse()

	db, err := gorm.Open(sqlite.Open(*dbPath), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		log.Fatalf("打开数据库失败: %v", err)
	}

	var rows []model.CheckupResult
	if err := db.Where("abnormal_flag = ? OR item_name LIKE ?", model.IndicatorUnknown, "%乙型肝炎病毒表面抗体%").
		Order("id").Find(&rows).Error; err != nil {
		log.Fatalf("查询体检结果失败: %v", err)
	}

	changed := 0
	for i := range rows {
		r := rows[i]
		newFlag := service.RecomputeAbnormalFlag(r.ItemName, r.ValueText, r.ValueNumeric, r.ReferenceRange, r.Abnormality)
		newAbn := r.Abnormality
		if strings.TrimSpace(newAbn) == "" {
			switch newFlag {
			case model.IndicatorHigh:
				newAbn = "偏高"
			case model.IndicatorLow:
				newAbn = "偏低"
			}
		}
		if newFlag == r.AbnormalFlag && newAbn == r.Abnormality {
			continue
		}
		changed++
		fmt.Printf("id=%d %s %s -> %s value=%q\n", r.ID, r.ItemName, r.AbnormalFlag, newFlag, r.ValueText)
		if *dryRun {
			continue
		}
		updates := map[string]interface{}{"abnormal_flag": newFlag}
		if newAbn != r.Abnormality {
			updates["abnormality"] = newAbn
		}
		if err := db.Model(&model.CheckupResult{}).Where("id = ?", r.ID).Updates(updates).Error; err != nil {
			log.Fatalf("更新 id=%d 失败: %v", r.ID, err)
		}
	}
	fmt.Printf("total=%d changed=%d\n", len(rows), changed)
}
