package seeders

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
}

func database(ctx context.Context) error {
	userCount, err := model.Query[models.User]().Count(ctx)
	if err != nil {
		return err
	}
	if userCount == 0 {
		hashed, err := hash.Make(ctx, "password")
		if err != nil {
			return err
		}
		user := models.User{
			Name:     "Ahmed Ammar",
			Email:    "ahmed@family.local",
			Password: hashed,
		}
		if err := model.Create(ctx, &user); err != nil {
			return err
		}
	}

	profileCount, err := model.Query[models.Profile]().Count(ctx)
	if err != nil || profileCount > 0 {
		return err
	}

	strPtr := func(s string) *string { return &s }

	ahmed := models.Profile{Name: "Ahmed", Slug: "ahmed", Type: models.ProfileTypePerson, Color: strPtr("#2563eb"), Notes: strPtr("Household admin & primary documents")}
	nadia := models.Profile{Name: "Nadia", Slug: "nadia", Type: models.ProfileTypePerson, Color: strPtr("#7c3aed")}
	adam := models.Profile{Name: "Adam", Slug: "adam", Type: models.ProfileTypePerson, Color: strPtr("#059669")}
	apartment := models.Profile{Name: "Berlin Apartment", Slug: "berlin-apartment", Type: models.ProfileTypeProperty, Color: strPtr("#d97706"), Notes: strPtr("Primary residence lease, utilities, and warranties")}
	golf := models.Profile{Name: "VW Golf", Slug: "vw-golf", Type: models.ProfileTypeVehicle, Color: strPtr("#475569"), Notes: strPtr("Family car registration, insurance, and TÜV")}

	for _, p := range []*models.Profile{&ahmed, &nadia, &adam, &apartment, &golf} {
		if err := model.Create(ctx, p); err != nil {
			return err
		}
	}

	createCat := func(name string, parentID *int64, profileTypes *string, order int64) (models.Category, error) {
		c := models.Category{
			Name:         name,
			Slug:         models.Slugify(name),
			ParentID:     parentID,
			ProfileTypes: profileTypes,
			SortOrder:    order,
		}
		err := model.Create(ctx, &c)
		return c, err
	}

	identity, err := createCat("Identity", nil, strPtr("person"), 1)
	if err != nil {
		return err
	}
	passports, err := createCat("Passports", &identity.ID, strPtr("person"), 1)
	if err != nil {
		return err
	}
	_, err = createCat("National IDs", &identity.ID, strPtr("person"), 2)
	if err != nil {
		return err
	}
	_, err = createCat("Driver's Licenses", &identity.ID, strPtr("person"), 3)
	if err != nil {
		return err
	}

	health, err := createCat("Health", nil, strPtr("person"), 2)
	if err != nil {
		return err
	}
	dental, err := createCat("Dental", &health.ID, strPtr("person"), 1)
	if err != nil {
		return err
	}
	_, err = createCat("Insurance", &health.ID, strPtr("person"), 2)
	if err != nil {
		return err
	}

	finance, err := createCat("Finance", nil, nil, 3)
	if err != nil {
		return err
	}
	_, err = createCat("Invoices", &finance.ID, nil, 1)
	if err != nil {
		return err
	}
	_, err = createCat("Taxes", &finance.ID, nil, 2)
	if err != nil {
		return err
	}

	home, err := createCat("Home", nil, strPtr("property"), 4)
	if err != nil {
		return err
	}
	leaseCat, err := createCat("Lease & Contracts", &home.ID, strPtr("property"), 1)
	if err != nil {
		return err
	}
	_, err = createCat("Utilities", &home.ID, strPtr("property"), 2)
	if err != nil {
		return err
	}

	vehicle, err := createCat("Vehicle", nil, strPtr("vehicle"), 5)
	if err != nil {
		return err
	}
	carInsCat, err := createCat("Insurance", &vehicle.ID, strPtr("vehicle"), 1)
	if err != nil {
		return err
	}
	_, err = createCat("Service & TÜV", &vehicle.ID, strPtr("vehicle"), 2)
	if err != nil {
		return err
	}

	tagTax := models.Tag{Name: "tax-2026", Slug: "tax-2026", Color: strPtr("#0f766e")}
	tagVisa := models.Tag{Name: "visa-application", Slug: "visa-application", Color: strPtr("#4f46e5")}
	tagReimburse := models.Tag{Name: "reimbursement", Slug: "reimbursement", Color: strPtr("#b45309")}
	tagRenewal := models.Tag{Name: "renewal", Slug: "renewal", Color: strPtr("#dc2626")}
	for _, t := range []*models.Tag{&tagTax, &tagVisa, &tagReimburse, &tagRenewal} {
		if err := model.Create(ctx, t); err != nil {
			return err
		}
	}

	// 1. Ahmed's Passport (Pinned, with Current scan + Companion Passport Photo + Expired 2016 passport)
	passportEntity := models.DocumentEntity{
		PrimaryProfileID: ahmed.ID,
		CategoryID:       &passports.ID,
		Title:            "Ahmed's Passport",
		Slug:             "ahmeds-passport",
		Description:      strPtr("Current biometric passport, biometric photo for visa applications, and archived 2016 passport."),
		IsPinned:         true,
	}
	if err := model.Create(ctx, &passportEntity); err != nil {
		return err
	}
	if _, err := model.Sync(ctx, &passportEntity, "tags", []int64{tagVisa.ID}); err != nil {
		return err
	}

	saveTextVersion := func(entity *models.DocumentEntity, filename, content string, v models.DocumentVersion, tagIDs []int64) error {
		rel, err := actions.BuildStorageRelPath(ctx, entity, filename)
		if err != nil {
			return err
		}
		n, err := actions.SaveUploadedReader(rel, strings.NewReader(content))
		if err != nil {
			return err
		}
		v.DocumentEntityID = entity.ID
		v.OriginalFilename = filename
		v.StoragePath = rel
		v.MimeType = "text/plain"
		v.FileSize = n
		v.OCRStatus = models.OCRStatusCompleted
		v.OCRText = strPtr(content)
		if err := model.Create(ctx, &v); err != nil {
			return err
		}
		if len(tagIDs) > 0 {
			_, err = model.Sync(ctx, &v, "tags", tagIDs)
			return err
		}
		return nil
	}

	if err := saveTextVersion(&passportEntity, "ahmed-passport-2026.txt", "PASSPORT\nHolder: Ahmed Ammar\nDocument No: P2026-994812\nIssued: 2026-03-10\nExpires: 2036-03-09\nPlace of Issue: Berlin", models.DocumentVersion{
		Label:     strPtr("2026 Biometric Passport"),
		Status:    models.VersionStatusCurrent,
		IssuedOn:  strPtr("2026-03-10"),
		ExpiresOn: strPtr("2036-03-09"),
		Notes:     strPtr("Renewed at Berlin office; valid for 10 years."),
	}, nil); err != nil {
		return err
	}

	// Companion passport photo PNG
	photoRel, err := actions.BuildStorageRelPath(ctx, &passportEntity, "ahmed-passport-photo.png")
	if err != nil {
		return err
	}
	photoBytes := makeSamplePassportPNG()
	photoSize, err := actions.SaveUploadedReader(photoRel, bytes.NewReader(photoBytes))
	if err != nil {
		return err
	}
	photoVersion := models.DocumentVersion{
		DocumentEntityID: passportEntity.ID,
		Label:            strPtr("Biometric Passport Photo (35x45mm)"),
		Status:           models.VersionStatusCurrent,
		IsCompanion:      true,
		OriginalFilename: "ahmed-passport-photo.png",
		StoragePath:      photoRel,
		MimeType:         "image/png",
		FileSize:         photoSize,
		IssuedOn:         strPtr("2026-03-01"),
		Notes:            strPtr("Digital studio photo approved for Schengen and US visas."),
		OCRStatus:        models.OCRStatusSkipped,
	}
	if err := model.Create(ctx, &photoVersion); err != nil {
		return err
	}

	if err := saveTextVersion(&passportEntity, "ahmed-passport-2016.txt", "PASSPORT (EXPIRED)\nHolder: Ahmed Ammar\nDocument No: P2016-310442\nIssued: 2016-03-15\nExpires: 2026-03-14", models.DocumentVersion{
		Label:     strPtr("2016 Passport (Expired)"),
		Status:    models.VersionStatusExpired,
		IssuedOn:  strPtr("2016-03-15"),
		ExpiresOn: strPtr("2026-03-14"),
		Notes:     strPtr("Kept for historical travel stamps and previous visa numbers."),
	}, nil); err != nil {
		return err
	}

	// 2. Dental Invoice (cross-linked via tax-2026 and reimbursement tags)
	dentalEntity := models.DocumentEntity{
		PrimaryProfileID: ahmed.ID,
		CategoryID:       &dental.ID,
		Title:            "Dental Checkup & Cleaning",
		Slug:             "dental-checkup-cleaning",
		Description:      strPtr("Annual dental prophylaxis invoice submitted for private insurance reimbursement and 2026 taxes."),
	}
	if err := model.Create(ctx, &dentalEntity); err != nil {
		return err
	}
	if _, err := model.Sync(ctx, &dentalEntity, "tags", []int64{tagTax.ID, tagReimburse.ID}); err != nil {
		return err
	}
	if err := saveTextVersion(&dentalEntity, "zahnarzt-mitte-inv-2026-441.txt", "INVOICE #INV-2026-441\nZahnarztpraxis Mitte Berlin\nPatient: Ahmed Ammar\nService: Professional Teeth Cleaning\nTotal: 185.00 EUR\nDue Date: 2027-01-15", models.DocumentVersion{
		Label:           strPtr("2026 Invoice"),
		Status:          models.VersionStatusCurrent,
		IssuedOn:        strPtr("2026-12-10"),
		InvoiceVendor:   strPtr("Zahnarztpraxis Mitte"),
		InvoiceNumber:   strPtr("INV-2026-441"),
		InvoiceDate:     strPtr("2026-12-10"),
		InvoiceDueDate:  strPtr("2027-01-15"),
		InvoiceAmount:   strPtr("185.00"),
		InvoiceCurrency: strPtr("EUR"),
		InvoiceStatus:   strPtr(models.InvoiceStatusUnpaid),
	}, []int64{tagTax.ID}); err != nil {
		return err
	}

	// 3. Berlin Apartment Lease (Primary: Apartment, Secondary: Ahmed & Nadia)
	leaseEntity := models.DocumentEntity{
		PrimaryProfileID: apartment.ID,
		CategoryID:       &leaseCat.ID,
		Title:            "Berlin Apartment Lease",
		Slug:             "berlin-apartment-lease",
		Description:      strPtr("Signed residential rental agreement shared across Apartment, Ahmed, and Nadia."),
		IsPinned:         true,
	}
	if err := model.Create(ctx, &leaseEntity); err != nil {
		return err
	}
	if _, err := model.Sync(ctx, &leaseEntity, "secondary_profiles", []int64{ahmed.ID, nadia.ID}); err != nil {
		return err
	}
	if err := saveTextVersion(&leaseEntity, "mietvertrag-berlin-2024.txt", "MIETVERTRAG\nTenants: Ahmed Ammar, Nadia Ammar\nAddress: Prenzlauer Berg, Berlin\nMonthly Rent: 1,650 EUR", models.DocumentVersion{
		Label:    strPtr("Signed Lease 2024"),
		Status:   models.VersionStatusCurrent,
		IssuedOn: strPtr("2024-06-01"),
	}, nil); err != nil {
		return err
	}

	// 4. VW Golf Insurance (Expiring soon, tagged renewal + tax-2026)
	carInsEntity := models.DocumentEntity{
		PrimaryProfileID: golf.ID,
		CategoryID:       &carInsCat.ID,
		Title:            "VW Golf Insurance Policy",
		Slug:             "vw-golf-insurance-policy",
		Description:      strPtr("Comprehensive annual vehicle insurance policy."),
	}
	if err := model.Create(ctx, &carInsEntity); err != nil {
		return err
	}
	if _, err := model.Sync(ctx, &carInsEntity, "secondary_profiles", []int64{ahmed.ID}); err != nil {
		return err
	}
	if _, err := model.Sync(ctx, &carInsEntity, "tags", []int64{tagRenewal.ID, tagTax.ID}); err != nil {
		return err
	}
	if err := saveTextVersion(&carInsEntity, "allianz-golf-2026.txt", "ALLIANZ KFZ VERSICHERUNG\nVehicle: VW Golf VIII\nPolicy: KFZ-884120\nValid Until: 2027-01-31\nAnnual Premium: 640.00 EUR", models.DocumentVersion{
		Label:           strPtr("2026 Annual Policy"),
		Status:          models.VersionStatusCurrent,
		IssuedOn:        strPtr("2026-02-01"),
		ExpiresOn:       strPtr("2027-01-31"),
		InvoiceVendor:   strPtr("Allianz KFZ"),
		InvoiceNumber:   strPtr("KFZ-884120"),
		InvoiceDate:     strPtr("2026-01-20"),
		InvoiceAmount:   strPtr("640.00"),
		InvoiceCurrency: strPtr("EUR"),
		InvoiceStatus:   strPtr(models.InvoiceStatusPaid),
	}, nil); err != nil {
		return err
	}

	for _, id := range []int64{passportEntity.ID, dentalEntity.ID, leaseEntity.ID, carInsEntity.ID} {
		if err := actions.ReindexEntity(ctx, id); err != nil {
			return err
		}
	}

	return nil
}

func makeSamplePassportPNG() []byte {
	w, h := 210, 270
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	bg := color.RGBA{R: 236, G: 242, B: 248, A: 255}
	head := color.RGBA{R: 71, G: 85, B: 105, A: 255}
	shoulders := color.RGBA{R: 30, G: 58, B: 138, A: 255}
	border := color.RGBA{R: 203, G: 213, B: 225, A: 255}

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := bg
			if x < 4 || x >= w-4 || y < 4 || y >= h-4 {
				c = border
			} else {
				dx, dy := x-w/2, y-105
				if dx*dx+dy*dy <= 42*42 {
					c = head
				}
				sx, sy := x-w/2, y-245
				if (sx*sx)/(82*82)+(sy*sy)/(80*80) <= 1 && y >= 165 {
					c = shoulders
				}
			}
			img.Set(x, y, c)
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}
