package database

import (
	"gorm.io/gorm"

	"health-manegment/internal/model"
)

func pf(v float64) *float64 { return &v }

type checkupIndicatorSeed struct {
	Code        string
	Name        string
	Category    string
	Unit        string
	Min         *float64
	Max         *float64
	RefText     string
	Description string
	SortOrder   int
}

var checkupIndicatorSeeds = []checkupIndicatorSeed{
	// 一般检查
	{"height", "身高", model.CheckupCatGeneral, "cm", nil, nil, "", "身高是评估体重指数（BMI）及生长发育、营养状态的基础指标。", 10},
	{"weight", "体重", model.CheckupCatGeneral, "kg", nil, nil, "", "体重需结合身高计算 BMI 综合评估超重、肥胖或消瘦；短期明显波动需关注水钠潴留、营养或内分泌因素。", 11},
	{"bmi", "体重指数（BMI）", model.CheckupCatGeneral, "kg/m²", pf(18.5), pf(23.99), "18.5—23.99", "BMI=体重(kg)÷身高(m)²，用于筛查超重与肥胖（≥24 超重，≥28 肥胖）。偏高常见于饮食过量、缺乏运动、代谢综合征；偏低见于营养不良或消耗性疾病。建议控制总热量、规律有氧与力量运动，并定期监测体重、腰围、血压、血糖、血脂和尿酸。", 12},
	{"systolic_bp", "收缩压", model.CheckupCatGeneral, "mmHg", pf(90), pf(139), "90—139", "收缩压反映心脏射血时动脉内压力。≥140mmHg 提示高血压可能，与心脑血管、肾脏风险相关；偏高常与盐摄入过多、肥胖、精神紧张、睡眠不足有关。建议低盐饮食、控制体重、规律监测血压，必要时心内科就诊。", 13},
	{"diastolic_bp", "舒张压", model.CheckupCatGeneral, "mmHg", pf(60), pf(89), "60—89", "舒张压反映心脏舒张期动脉弹性与阻力。≥90mmHg 提示高血压可能；偏高常见于肥胖、交感神经兴奋、饮酒及高盐饮食。建议改善生活方式并规律监测，必要时心内科评估。", 14},
	{"heart_rate", "心率", model.CheckupCatGeneral, "次/分", pf(60), pf(100), "60—100", "静息心率正常 60—100 次/分。过快可见于紧张、贫血、甲亢、发热或心律失常；过慢可见于运动员或传导异常。建议结合心电图评估。", 15},

	// 血常规
	{"wbc", "白细胞计数（WBC）", model.CheckupCatBlood, "10^9/L", pf(3.5), pf(9.5), "3.5—9.5", "白细胞是机体免疫防御细胞。升高常见于细菌感染、炎症、应激、吸烟或血液系统疾病；降低可见于病毒感染、药物影响或骨髓抑制。需结合症状及分类计数判断。", 110},
	{"rbc", "红细胞计数（RBC）", model.CheckupCatBlood, "10^12/L", pf(4.0), pf(5.5), "4.0—5.5", "红细胞负责携氧。升高可见于脱水、慢性缺氧、吸烟等；降低提示贫血可能，需结合血红蛋白、MCV 等进一步判断原因。", 111},
	{"hgb", "血红蛋白（HGB）", model.CheckupCatBlood, "g/L", pf(130), pf(175), "130—175", "血红蛋白是判断贫血的核心指标。偏低常见于缺铁性贫血、慢性失血、营养不良等；偏高可见于脱水、吸烟、慢性缺氧。建议结合铁代谢、便潜血等明确原因。", 112},
	{"hct", "红细胞压积（HCT）", model.CheckupCatBlood, "%", pf(40), pf(50), "40—50", "反映红细胞在全血中所占比例。偏高常见于血液浓缩、脱水、吸烟；偏低常见于贫血或血液稀释。需结合血红蛋白等综合分析。", 113},
	{"mcv", "平均红细胞体积（MCV）", model.CheckupCatBlood, "fL", pf(82), pf(100), "82—100", "MCV 用于贫血形态学分类：偏低常见于缺铁性贫血、地中海贫血；偏高可见于巨幼细胞性贫血、饮酒、肝病等。", 114},
	{"mch", "平均血红蛋白量（MCH）", model.CheckupCatBlood, "pg", pf(27), pf(34), "27—34", "反映每个红细胞平均血红蛋白含量，需结合 MCV、MCHC 判断贫血类型。", 115},
	{"mchc", "平均血红蛋白浓度（MCHC）", model.CheckupCatBlood, "g/L", pf(316), pf(354), "316—354", "反映红细胞内血红蛋白浓度，异常时需结合 MCV、MCH 及铁代谢检查综合判断。", 116},
	{"rdw_cv", "红细胞分布宽度变异系数（RDW-CV）", model.CheckupCatBlood, "%", pf(11), pf(15.5), "11—15.5", "反映红细胞体积大小不均程度，升高常见于缺铁性贫血、造血异常等。", 117},
	{"plt", "血小板计数（PLT）", model.CheckupCatBlood, "10^9/L", pf(125), pf(350), "125—350", "血小板参与止血与凝血。偏高可见于感染、炎症、缺铁、脾切除等；偏低可见于病毒感染、药物、免疫性血小板减少等，需结合临床及复查判断。", 118},
	{"mpv", "平均血小板体积（MPV）", model.CheckupCatBlood, "fL", pf(7.4), pf(12.5), "7.4—12.5", "反映血小板平均大小，常与血小板计数结合评估血小板生成与破坏情况。", 119},
	{"lymph_pct", "淋巴细胞百分比（LYMPH%）", model.CheckupCatBlood, "%", pf(20), pf(50), "20—50", "淋巴细胞参与病毒免疫与慢性炎症反应。比例异常需结合绝对值及白细胞总数综合判断。", 120},
	{"neut_pct", "中性粒细胞百分比（NEUT%）", model.CheckupCatBlood, "%", pf(40), pf(75), "40—75", "中性粒细胞是急性细菌感染与炎症的主要反应细胞。升高常见于感染、应激、吸烟；降低可见于病毒感染或药物影响。", 121},
	{"mono_pct", "单核细胞百分比（MONO%）", model.CheckupCatBlood, "%", pf(3), pf(10), "3—10", "单核细胞参与吞噬与免疫调节，轻度升高常见于感染恢复期、慢性炎症或应激。", 122},
	{"eos_pct", "嗜酸性粒细胞百分比（EO%）", model.CheckupCatBlood, "%", pf(0.4), pf(8), "0.4—8", "嗜酸性粒细胞升高常见于过敏性疾病、湿疹、哮喘、寄生虫感染等。", 123},
	{"baso_pct", "嗜碱性粒细胞百分比（BASO%）", model.CheckupCatBlood, "%", pf(0), pf(1), "0—1", "嗜碱性粒细胞比例升高较少见，可见于过敏性疾病或骨髓增殖性疾病，需结合绝对值判断。", 124},
	{"lymph_abs", "淋巴细胞绝对值（LYMPH#）", model.CheckupCatBlood, "10^9/L", pf(1.1), pf(3.2), "1.1—3.2", "反映循环淋巴细胞数量，降低可见于病毒感染、应激、激素使用；升高可见于病毒感染、结核等。", 125},
	{"neut_abs", "中性粒细胞绝对值（NEUT#）", model.CheckupCatBlood, "10^9/L", pf(1.8), pf(6.3), "1.8—6.3", "中性粒细胞绝对值升高常见于细菌感染、炎症、应激；降低可见于病毒感染、药物或骨髓抑制。", 126},
	{"mono_abs", "单核细胞绝对值（MONO#）", model.CheckupCatBlood, "10^9/L", pf(0.1), pf(0.6), "0.1—0.6", "单核细胞绝对值轻度升高常见于感染恢复期、慢性炎症、吸烟或应激，多无特异意义；持续明显升高建议复查血常规并血液科评估。", 127},
	{"eos_abs", "嗜酸性粒细胞绝对值（EO#）", model.CheckupCatBlood, "10^9/L", pf(0.02), pf(0.52), "0.02—0.52", "升高常见于过敏体质、过敏性鼻炎、哮喘、湿疹及寄生虫感染，建议结合过敏史评估。", 128},
	{"baso_abs", "嗜碱性粒细胞绝对值（BASO#）", model.CheckupCatBlood, "10^9/L", pf(0), pf(0.06), "0—0.06", "升高可见于过敏反应或骨髓增殖性疾病，需结合其他血常规指标判断。", 129},

	// 生化检验
	{"alt", "丙氨酸氨基转移酶（ALT）", model.CheckupCatBiochem, "U/L", pf(9), pf(50), "9—50", "ALT 主要存在于肝细胞，是反映肝细胞损伤最敏感的指标之一。升高常见于脂肪肝、饮酒、熬夜、病毒性肝炎、药物或保健品影响。建议控制体重、戒酒、规律作息，复查肝功能；持续升高需消化/肝病科就诊。", 210},
	{"ast", "天门冬氨酸氨基转移酶（AST）", model.CheckupCatBiochem, "U/L", pf(15), pf(40), "15—40", "AST 分布在肝脏、心肌、骨骼肌等。升高可见于肝损伤、饮酒、剧烈运动、心肌损伤等，需结合 ALT、GGT 及临床判断。", 211},
	{"ggt", "γ-谷氨酰转移酶（GGT）", model.CheckupCatBiochem, "U/L", pf(10), pf(60), "10—60", "GGT 升高常见于饮酒、脂肪肝、胆道疾病及药物影响，是酒精性肝损伤和胆汁淤积的敏感指标。建议限酒、控制体重并复查。", 212},
	{"tp", "总蛋白", model.CheckupCatBiochem, "g/L", pf(65), pf(85), "65—85", "总蛋白由白蛋白和球蛋白组成，反映营养状态与肝脏合成功能；异常时需结合白蛋白及球蛋白分析。", 213},
	{"alb", "白蛋白", model.CheckupCatBiochem, "g/L", pf(40), pf(55), "40—55", "白蛋白由肝脏合成，用于评估营养状态与肝功能；偏低可见于营养不良、肝病、肾病丢失等。", 214},
	{"tbil", "总胆红素", model.CheckupCatBiochem, "μmol/L", pf(3.4), pf(20.5), "3.4—20.5", "总胆红素升高可见于肝胆疾病、溶血或体质性黄疸；轻度升高需结合直接/间接胆红素判断。", 215},
	{"dbil", "直接胆红素", model.CheckupCatBiochem, "μmol/L", nil, pf(10), "0—10", "直接胆红素升高多见于胆道梗阻、胆汁淤积或肝细胞性黄疸，建议结合总胆红素、间接胆红素及肝胆影像评估。", 216},
	{"ibil", "间接胆红素", model.CheckupCatBiochem, "μmol/L", nil, nil, "", "间接胆红素升高可见于溶血性疾病、Gilbert 综合征等，建议结合血常规、网织红细胞及肝功能复查。", 217},
	{"hba1c", "糖化血红蛋白", model.CheckupCatBiochem, "%", pf(4.0), pf(6.0), "4.0—6.0", "糖化血红蛋白反映近 2—3 个月平均血糖水平，升高提示血糖控制不佳或糖尿病风险，建议结合空腹血糖及内分泌科评估。", 228},
	{"tc", "总胆固醇（TC）", model.CheckupCatBiochem, "mmol/L", nil, pf(5.2), "0—5.2", "总胆固醇升高是动脉粥样硬化与心脑血管疾病的危险因素，与高脂饮食、肥胖、缺乏运动、遗传有关。建议减少饱和脂肪和反式脂肪摄入，增加膳食纤维与运动，必要时内科评估是否需要调脂治疗。", 220},
	{"tg", "甘油三酯（TG）", model.CheckupCatBiochem, "mmol/L", nil, pf(1.7), "0—1.7", "甘油三酯升高常见于高糖高脂饮食、饮酒、肥胖、缺乏运动及代谢综合征，明显升高还会增加胰腺炎风险。建议控制精制糖与酒精摄入、减重、规律有氧运动，复查血脂。", 221},
	{"hdl_c", "高密度脂蛋白胆固醇（HDL-C）", model.CheckupCatBiochem, "mmol/L", pf(1.04), nil, "≥1.04", "HDL-C 被称为“好胆固醇”，有助于清除多余胆固醇，偏低是心血管风险因素，常见于缺乏运动、吸烟、肥胖、高甘油三酯血症。建议规律有氧运动、戒烟、控制体重；对抗氧化与血管保护有益。", 222},
	{"ldl_c", "低密度脂蛋白胆固醇（LDL-C）", model.CheckupCatBiochem, "mmol/L", nil, pf(3.37), "0—3.37", "LDL-C 是动脉粥样硬化性心血管疾病的核心致病性危险因素，升高与冠心病、脑卒中风险密切相关，常与高脂饮食、肥胖、缺乏运动相关。建议低脂饮食、规律运动、控制体重；若持续升高或合并其他危险因素，应心内科/内分泌科评估是否需药物干预。", 223},
	{"urea", "尿素（UREA）", model.CheckupCatBiochem, "mmol/L", pf(2.6), pf(7.5), "2.6—7.5", "尿素是蛋白质代谢产物，升高可见于肾功能减退、脱水、高蛋白饮食或消化道出血；降低可见于营养不良、肝病。", 224},
	{"cr", "肌酐（CREA）", model.CheckupCatBiochem, "μmol/L", pf(57), pf(97), "57—97", "肌酐是评估肾小球滤过功能的常用指标，升高提示肾功能可能受损，可见于肾脏疾病、脱水、剧烈运动或高蛋白饮食；需结合尿素、尿酸、尿常规及肾脏超声综合判断。", 225},
	{"ua", "尿酸（UA）", model.CheckupCatBiochem, "μmol/L", pf(208), pf(428), "208—428", "尿酸是嘌呤代谢终产物，升高（高尿酸血症）常见于高嘌呤饮食、饮酒、果糖饮料、肥胖及肾功能减退，可增加痛风、尿酸性肾结石及代谢综合征风险。建议限制动物内脏、海鲜、浓肉汤和酒类，多饮水（每日 1500—2000ml），控制体重，定期复查；如有关节红肿疼痛需风湿免疫科就诊。", 226},
	{"fpg", "空腹血糖（GLU）", model.CheckupCatBiochem, "mmol/L", pf(3.9), pf(6.1), "3.9—6.1", "空腹血糖反映基础糖代谢状态。升高（6.1—6.9 为空腹血糖受损）提示糖调节异常及糖尿病风险；偏低可见于空腹过久、胰岛素瘤或药物影响。建议控制精制碳水、规律运动、监测血糖及糖化血红蛋白。", 227},

	// 尿常规
	{"urine_pro", "尿蛋白（PRO）", model.CheckupCatUrine, "", nil, nil, "阴性", "尿蛋白阳性可见于剧烈运动、发热等生理性因素，也可能提示肾小球或肾小管病变；持续阳性建议复查尿常规、尿微量白蛋白及肾功能。", 310},
	{"urine_glu", "尿糖（GLU）", model.CheckupCatUrine, "", nil, nil, "阴性", "尿糖阳性常见于血糖明显升高（如糖尿病）、肾性糖尿或短时间大量摄入糖分，建议检测空腹血糖及糖化血红蛋白。", 311},
	{"urine_bld", "尿潜血（BLD）", model.CheckupCatUrine, "", nil, nil, "阴性", "尿潜血阳性可见于泌尿系结石、感染、剧烈运动、月经污染或肾脏疾病，建议复查尿常规并结合泌尿系超声评估。", 312},
	{"urine_leu", "白细胞（LEU）", model.CheckupCatUrine, "", nil, nil, "阴性", "尿白细胞阳性常提示泌尿系统感染或炎症，需结合尿频、尿急、尿痛等症状及尿培养判断。", 313},
	{"urine_cast", "尿沉渣管型", model.CheckupCatUrine, "个/LP", nil, nil, "0", "尿沉渣管型正常一般无或偶见透明管型，增多可见于肾脏疾病或尿液浓缩，需结合尿蛋白及肾功能判断。", 314},
	{"urine_epithelial", "尿沉渣上皮细胞", model.CheckupCatUrine, "/HP", nil, pf(5), "0—5 /HP", "尿沉渣上皮细胞少量可见于正常，明显增多可能提示尿路感染或标本污染，建议复查尿常规。", 315},
	{"urine_crystal", "尿沉渣无机盐类", model.CheckupCatUrine, "/HP", nil, nil, "阴性", "尿沉渣无机盐类结晶少量常见于饮水少或饮食因素，反复增多需结合尿酸、尿液酸碱度及结石风险综合评估。", 316},
	{"urine_rbc", "尿镜检红细胞", model.CheckupCatUrine, "/HP", nil, pf(3), "0—3 /HP", "尿镜检红细胞增多可见于泌尿系结石、感染、剧烈运动、月经污染或肾脏疾病，建议复查尿常规并结合泌尿系超声评估。", 317},
	{"urine_wbc", "尿镜检白细胞", model.CheckupCatUrine, "/HP", nil, pf(5), "0—5 /HP", "尿镜检白细胞增多常提示泌尿系统感染或炎症，需结合尿频、尿急、尿痛等症状及尿培养判断。", 318},

	// 肿瘤标志物
	{"afp", "甲胎蛋白（AFP）", model.CheckupCatTumor, "ng/mL", nil, pf(7), "0—7", "AFP 主要用于肝癌高危人群筛查及辅助诊断，轻度升高也可见于肝炎、肝硬化活动期。建议结合腹部超声和肝功能复查；持续升高需肝病科进一步检查。", 410},
	{"cea", "癌胚抗原（CEA）", model.CheckupCatTumor, "ng/mL", nil, pf(5), "0—5", "CEA 升高可见于结直肠癌、肺癌、胃癌等，也可见于吸烟、炎症性肠病、肺炎等良性疾病。轻度升高建议戒烟、复查并遵医嘱完善相关检查。", 411},
	{"ca19_9", "糖类抗原 CA19-9", model.CheckupCatTumor, "U/mL", nil, pf(27), "0—27", "CA19-9 升高可见于胰腺、胆道、胃肠道疾病及部分良性疾病（如胰腺炎、胆管炎）。建议结合腹部超声、CT 等影像学检查，必要时消化科随访。", 412},
	{"tpsa", "总前列腺特异性抗原（tPSA）", model.CheckupCatTumor, "ng/mL", nil, pf(4), "0—4", "tPSA 用于前列腺疾病筛查，升高可见于前列腺炎、前列腺增生、前列腺癌及近期前列腺操作。建议泌尿外科复查、结合前列腺超声/磁共振评估。", 413},

	// 影像与功能检查
	{"us_liver", "腹部彩超（肝胆胰脾）", model.CheckupCatImaging, "", nil, nil, "未见明显异常", "腹部超声用于筛查脂肪肝、肝囊肿、肝血管瘤、肝内占位、胆囊结石、胆囊息肉、肾脏结石等。发现脂肪肝建议控制体重、减少精制糖与酒精、运动；肝内低密度影/血管瘤需结合超声或增强影像随访；肾囊肿与胆囊壁改变多需定期复查腹部超声。", 510},
	{"us_thyroid", "甲状腺彩超", model.CheckupCatImaging, "", nil, nil, "未见明显异常", "甲状腺超声用于评估甲状腺结节、囊性结节、腺体回声及血供。TI-RADS 3 类及以下多为良性，建议 6—12 个月复查甲状腺超声；如结节分级升高、明显增大或出现压迫症状，需甲状腺外科/内分泌科评估。甲状腺囊性结节及回声欠均需规律随访。", 511},
	{"us_carotid", "颈动脉彩超", model.CheckupCatImaging, "", nil, nil, "未见明显异常", "颈动脉超声评估血管壁厚度与斑块，是动脉粥样硬化的重要窗口。内中膜增厚或斑块形成与高脂血症、高血压、吸烟、年龄相关；建议控制血脂、血压、血糖，戒烟限酒，必要时内科评估他汀等药物治疗，并每年复查。", 512},
	{"us_kidney", "泌尿系/肾脏彩超", model.CheckupCatImaging, "", nil, nil, "未见明显异常", "肾脏超声可发现肾结石、肾囊肿、肾积水及占位。单纯性肾囊肿常规定期复查；结石或积水需结合尿常规、肾功能及泌尿外科建议处理。", 513},
	{"us_prostate", "前列腺彩超", model.CheckupCatImaging, "", nil, nil, "未见明显异常", "前列腺超声用于评估前列腺大小、钙化及增生，异常时可结合 tPSA、排尿症状及泌尿外科评估。", 514},
	{"us_pelvis", "盆腔/膀胱彩超", model.CheckupCatImaging, "", nil, nil, "未见明显异常", "盆腔超声用于评估膀胱、前列腺或女性生殖系统结构，异常需结合专科评估及随访。", 515},
	{"ct_chest", "胸部 CT", model.CheckupCatImaging, "", nil, nil, "未见明显异常", "胸部 CT 用于筛查肺部结节、炎症、肺气肿及纵隔病变。肺结节需按大小、密度与 Lung-RADS 分级随访；建议戒烟、避免油烟及粉尘暴露，按呼吸科/胸外科建议定期复查胸部 CT。", 516},
	{"dr_chest", "胸部 X 线摄片", model.CheckupCatImaging, "", nil, nil, "未见明显异常", "胸片用于筛查肺部及心影大血管异常；发现异常或可疑结节需进一步胸部 CT 检查，吸烟者建议定期低剂量胸部 CT 筛查。", 517},
	{"ecg", "心电图", model.CheckupCatCardio, "", nil, nil, "正常心电图", "心电图用于筛查心律失常、心肌缺血、传导异常等。报告异常（如 ST-T 改变、传导阻滞、电轴偏移）建议结合症状心内科复查心电图、必要时心脏超声或动态心电图评估。", 518},
	{"clinical_findings", "临床检查异常发现", model.CheckupCatClinical, "", nil, nil, "未见明显异常", "内外科、眼科、口腔科等常规体格检查发现，如屈光不正、咽部充血、淋巴结或甲状腺触诊异常等，建议结合专科意见及随访复查。", 610},
	{"other_findings", "其他检查异常", model.CheckupCatOther, "", nil, nil, "未见明显异常", "其他检查发现的异常，建议结合报告原件的检查所见与医生建议进一步复查或专科就诊。", 710},
	{"subhealth", "亚健康检测", model.CheckupCatOther, "", nil, nil, "尚可", "亚健康检测用于评估疲劳等亚健康状态，轻度或中度疲劳反应建议劳逸结合、规律作息、保证睡眠，必要时专科就诊复查。", 711},
}

// ensureCheckupIndicators 幂等播种体检指标字典，已存在的指标不覆盖
func ensureCheckupIndicators(db *gorm.DB) error {
	for _, s := range checkupIndicatorSeeds {
		var existing model.CheckupIndicator
		err := db.Where("code = ?", s.Code).First(&existing).Error
		if err == nil {
			continue
		}
		if err != gorm.ErrRecordNotFound {
			return err
		}
		item := model.CheckupIndicator{
			Code:          s.Code,
			Name:          s.Name,
			Category:      s.Category,
			Unit:          s.Unit,
			ReferenceMin:  s.Min,
			ReferenceMax:  s.Max,
			ReferenceText: s.RefText,
			Description:   s.Description,
			SortOrder:     s.SortOrder,
		}
		if err := db.Create(&item).Error; err != nil {
			return err
		}
	}
	return nil
}
