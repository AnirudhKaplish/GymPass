package database

import (
	"log"
	"time"

	"gympass/backend/config"
	"gympass/backend/models"

	"golang.org/x/crypto/bcrypt"
)

const (
	DemoOwnerEmail    = "owner@gympass.com"
	DemoOwnerPassword = "owner12345"
	DemoMemberPhone   = "+910000000001" // not a real number
)

// SeedDatabase inserts a demo owner with two gyms so the app can be explored
// straight after install. It only runs when SEED_DEMO_DATA is on (the default in
// DEV_MODE) and the owners table is empty.
func SeedDatabase() {
	if !config.AppConfig.SeedDemoData {
		return
	}

	var ownerCount int64
	DB.Model(&models.Owner{}).Count(&ownerCount)
	if ownerCount > 0 {
		return
	}

	log.Println("[SEED] INFO: Seeding demo owner and gyms...")

	hash, err := bcrypt.GenerateFromPassword([]byte(DemoOwnerPassword), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("[SEED] ERROR: Failed to hash demo owner password: %v", err)
		return
	}

	owner := &models.Owner{
		Name:         "Demo Owner",
		Email:        DemoOwnerEmail,
		Phone:        "+919876543210",
		PasswordHash: string(hash),
	}
	if err := DB.Create(owner).Error; err != nil {
		log.Printf("[SEED] ERROR: Failed to seed demo owner: %v", err)
		return
	}

	gyms := []models.Gym{
		{
			OwnerID:       owner.ID,
			Name:          "Iron Paradise Gym",
			Description:   "Free weights, cardio floor and a functional training zone.",
			Address:       "100 Feet Road, Indiranagar, Bengaluru",
			City:          "Bengaluru",
			Latitude:      12.9784,
			Longitude:     77.6408,
			ContactNumber: "+91 98765 43210",
			OpeningTime:   "05:30",
			ClosingTime:   "22:30",
			Timezone:      "Asia/Kolkata",
			Status:        "active",
		},
		{
			OwnerID:       owner.ID,
			Name:          "FitHub Koramangala",
			Description:   "Strength and conditioning with certified trainers on the floor.",
			Address:       "80 Feet Road, Koramangala 4th Block, Bengaluru",
			City:          "Bengaluru",
			Latitude:      12.9352,
			Longitude:     77.6245,
			ContactNumber: "+91 98765 43211",
			OpeningTime:   "06:00",
			ClosingTime:   "22:00",
			Timezone:      "Asia/Kolkata",
			Status:        "active",
		},
	}

	for i := range gyms {
		if err := DB.Create(&gyms[i]).Error; err != nil {
			log.Printf("[SEED] ERROR: Failed to seed gym '%s': %v", gyms[i].Name, err)
			continue
		}

		plans := []models.Plan{
			{GymID: gyms[i].ID, Name: "Pay per hour", Type: models.PlanTypeHourly, Price: 100, ValidityDays: 0,
				Description: "Prepaid hours. Only the time you actually train is counted, and hours never expire.", Status: "active", IsVisible: true},
			{GymID: gyms[i].ID, Name: "Monthly", Type: models.PlanTypeMonthly, Price: 1500, ValidityDays: 30,
				Description: "Unlimited visits for 30 days.", Status: "active", IsVisible: true},
			{GymID: gyms[i].ID, Name: "Quarterly", Type: models.PlanTypeQuarterly, Price: 4000, ValidityDays: 90,
				Description: "Unlimited visits for 90 days.", Status: "active", IsVisible: true},
			{GymID: gyms[i].ID, Name: "Yearly", Type: models.PlanTypeYearly, Price: 12000, ValidityDays: 365,
				Description: "Unlimited visits for a full year.", Status: "active", IsVisible: true},
		}
		for j := range plans {
			if err := DB.Create(&plans[j]).Error; err != nil {
				log.Printf("[SEED] ERROR: Failed to seed plan '%s': %v", plans[j].Name, err)
			}
		}
	}

	if config.AppConfig.DemoMode {
		seedDemoMember(gyms[0].ID)
	}

	log.Printf("[SEED] INFO: Demo owner ready (email: %s, password: %s).", DemoOwnerEmail, DemoOwnerPassword)
}

// seedDemoMember adds the shared demo member with prepaid hours and a few past visits,
// so both demo dashboards have something to show.
func seedDemoMember(gymID uint) {
	name, age, gender := "Demo Member", 24, "other"
	member := &models.User{Phone: DemoMemberPhone, Name: &name, Age: &age, Gender: &gender, Status: "active"}
	if err := DB.Create(member).Error; err != nil {
		log.Printf("[SEED] ERROR: Failed to seed demo member: %v", err)
		return
	}

	var plan models.Plan
	if err := DB.Where("gym_id = ? AND type = ?", gymID, models.PlanTypeHourly).First(&plan).Error; err != nil {
		log.Printf("[SEED] ERROR: Failed to load the demo plan: %v", err)
		return
	}

	const bought = 10
	visitMinutes := []int{60, 90, 45}
	used := 0
	for _, m := range visitMinutes {
		used += m * 60
	}
	start := time.Now().UTC().AddDate(0, 0, -7)

	membership := &models.Membership{UserID: member.ID, GymID: gymID, PlanID: plan.ID, PlanName: plan.Name, PlanType: plan.Type,
		Status: "active", StartDate: start, TotalSeconds: bought * 3600, RemainingSeconds: bought*3600 - used}
	if err := DB.Create(membership).Error; err != nil {
		log.Printf("[SEED] ERROR: Failed to seed demo membership: %v", err)
		return
	}

	payment := &models.Payment{UserID: member.ID, GymID: gymID, PlanID: plan.ID, PlanName: plan.Name, PlanType: plan.Type,
		Method: models.PaymentMethodCash, Amount: plan.Price * bought, Hours: bought, Status: models.PaymentSuccess,
		MembershipID: &membership.ID, ResolvedAt: &start, CreatedAt: start}
	if err := DB.Create(payment).Error; err != nil {
		log.Printf("[SEED] ERROR: Failed to seed demo payment: %v", err)
	}

	for i, m := range visitMinutes {
		entry := start.AddDate(0, 0, 1+i*2)
		exit := entry.Add(time.Duration(m) * time.Minute)
		seconds, hours := m*60, float64(m)/60
		visit := &models.Session{UserID: member.ID, GymID: gymID, MembershipID: membership.ID, EntryTime: entry, ExitTime: &exit,
			DurationSeconds: &seconds, HoursDeducted: &hours, Status: models.SessionCompleted}
		if err := DB.Create(visit).Error; err != nil {
			log.Printf("[SEED] ERROR: Failed to seed demo visit: %v", err)
		}
	}
}
