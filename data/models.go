package data

import (
	"encoding/json"
	"log"
	"os"
	"path"
	"strings"
)

type Motion struct {
	Id         int    `json:"id"`
	VotingBody string `json:"voting_body"`
	MotionName string `json:"motion_name"`
	Date       string `json:"date"`
	Status     string `json:"status" validate:"oneof=Passed Rejected"`
	Source     string `json:"source"`
}

func ExportJSON(motions []Motion, outPath string) error {
	err := os.Mkdir("dist", 0755)
	if err != nil {
		if strings.Contains(err.Error(), "file exists") != true {
			log.Fatalf("Mkdir error: %s", err)
		}
	}
	filePath := path.Join("dist", outPath)
	data, err := json.Marshal(motions)
	if err != nil {
		log.Fatalf("Marshal error: %s", err)
	}
	err = os.WriteFile(filePath, data, 0644)
	if err != nil {
		log.Fatalf("WriteFile error: %s", err)
	}
	return nil
}

var Motions = []Motion{
	{
		Id:         1,
		VotingBody: "Legislative Assembly of Ontario",
		MotionName: "Motion 86: Crown Education on the Violence Link (Private Member's Motion: MPP Effie Triantafilopoulos)",
		Date:       "2026-11-18",
		Status:     "Passed",
		Source:     "https://www.ola.org/en/legislative-business/house-documents/parliament-44/session-1/2026-11-18/hansard-1",
	},
	{
		Id:         2,
		VotingBody: "Parliament of Canada (Senate & House of Commons)",
		MotionName: "Bill C-16: Protecting Victims Act (3rd Reading / Royal Assent)",
		Date:       "2026-06-18",
		Status:     "Passed",
		Source:     "https://www.parl.ca/legisinfo/en/bill/45-1/c-16",
	},
	{
		Id:         3,
		VotingBody: "Legislative Assembly of Ontario",
		MotionName: "Bill 136: Provincial Animal Welfare Services Act, 2019 (3rd Reading / Royal Assent)",
		Date:       "2019-12-05",
		Status:     "Passed",
		Source:     "https://www.ola.org/en/legislative-business/bills/parliament-42/session-1/bill-136",
	},
	{
		Id:         4,
		VotingBody: "National Assembly of Quebec",
		MotionName: "Bill 54: An Act to improve the legal situation of animals (3rd Reading)",
		Date:       "2021-06-10",
		Status:     "Passed",
		Source:     "https://www.assnat.qc.ca/en/travaux-parlementaires/projets-loi/projet-loi-54-41-1.html?appelant=MC",
	},
	{
		Id:         5,
		VotingBody: "New York State Legislature (Senate & Assembly)",
		MotionName: "Bill S5023A / A5823A: Mandatory Veterinary Reporting of Animal Cruelty",
		Date:       "2021-06-10",
		Status:     "Passed",
		Source:     "https://www.nysenate.gov/legislation/bills/2021/S5023",
	},
	{
		Id:         6,
		VotingBody: "Maine Legislature (House & Senate)",
		MotionName: "LD 1442 (HP 1054): An Act To Provide for Court-appointed Advocates for Justice in Animal Cruelty Cases (\"Franky's Law\")",
		Date:       "2019-06-14",
		Status:     "Passed",
		Source:     "https://www.mainelegislature.org/legis/bills/bills_129th/billtexts/HP105401.asp",
	},
	{
		Id:         7,
		VotingBody: "House of Commons of Canada",
		MotionName: "Bill C-246: Modernizing Animal Protections Act (2nd Reading Vote No. 120)",
		Date:       "2016-10-05",
		Status:     "Rejected",
		Source:     "https://www.parl.ca/legisinfo/en/bill/42-1/c-246",
	},
	{
		Id:         8,
		VotingBody: "Senate of Canada",
		MotionName: "Bill C-332: An Act to amend the Criminal Code (coercive control of intimate partner) (Died on Order Paper at Dissolution)",
		Date:       "2025-01-06",
		Status:     "Rejected",
		Source:     "https://www.parl.ca/legisinfo/en/bill/44-1/c-332",
	},
	{
		Id:         9,
		VotingBody: "House of Commons of Canada",
		MotionName: "Bill C-16 Report Stage Amendment (Motion No. 1)",
		Date:       "2026-06-08",
		Status:     "Rejected",
		Source:     "https://www.parl.ca/legisinfo/en/bill/45-1/c-16",
	},
	{
		Id:         10,
		VotingBody: "Colorado General Assembly",
		MotionName: "House Bill 07-1261: Mandatory Veterinary Reporting of Suspected Animal Cruelty (Colo. Rev. Stat. § 12-315-120)",
		Date:       "2007-05-31",
		Status:     "Passed",
		Source:     "https://law.justia.com/codes/colorado/title-12/health-care-professions-and-occupations/article-315/part-1/section-12-315-120/",
	},
}
