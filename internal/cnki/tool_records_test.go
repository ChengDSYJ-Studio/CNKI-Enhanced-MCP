package cnki

import "testing"

func TestMetadataLocalOnlyAmbiguousTitle(t *testing.T) {
	app, err := NewApp(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	if err := app.init(); err != nil {
		t.Fatal(err)
	}
	const title = "多模态情感识别综述"
	papers := app.Store.Upsert([]Paper{
		{Title: title, Authors: []string{"甲"}, Source: "期刊甲", Year: 2020},
		{Title: title, Authors: []string{"乙"}, Source: "期刊乙", Year: 2022},
		{Title: "唯一题名", Authors: []string{"丙"}, Source: "期刊丙", Year: 2024},
	})
	lookup := func(args MetadataArgs) map[string]any {
		t.Helper()
		args.LocalOnly = true
		got, err := app.Metadata(t.Context(), args)
		if err != nil {
			t.Fatal(err)
		}
		return got.(map[string]any)
	}

	t.Run("same title offers distinct candidates", func(t *testing.T) {
		got := lookup(MetadataArgs{Titles: []string{title}})
		if len(got["records"].([]map[string]any)) != 0 {
			t.Fatalf("ambiguous title resolved without a choice: %v", got)
		}
		errs, _ := got["errors"].([]map[string]any)
		if len(errs) != 1 || errs[0]["code"] != "IDENTITY_AMBIGUOUS" || errs[0]["title"] != title {
			t.Fatalf("missing ambiguity report: %v", got)
		}
		candidates, _ := errs[0]["candidates"].([]map[string]any)
		want := map[string]int{papers[0].Ref: 2020, papers[1].Ref: 2022}
		for _, c := range candidates {
			ref := c["record_ref"].(string)
			if c["year"] != want[ref] {
				t.Fatalf("unexpected candidate: %v", c)
			}
			delete(want, ref)
		}
		if len(want) != 0 {
			t.Fatalf("missing candidates: %v", want)
		}
	})
	t.Run("mixed batch preserves unique match", func(t *testing.T) {
		got := lookup(MetadataArgs{Titles: []string{title, "唯一题名", "未缓存"}})
		rows := got["records"].([]map[string]any)
		errs, _ := got["errors"].([]map[string]any)
		if len(rows) != 1 || rows[0]["record_ref"] != papers[2].Ref || len(errs) != 1 || errs[0]["title"] != title {
			t.Fatalf("mixed batch: %v", got)
		}
	})
	t.Run("explicit reference selects one paper", func(t *testing.T) {
		got := lookup(MetadataArgs{RecordRefs: []string{papers[1].Ref}})
		rows := got["records"].([]map[string]any)
		if len(rows) != 1 || rows[0]["year"] != 2022 || got["errors"] != nil {
			t.Fatalf("reference lookup: %v", got)
		}
	})
	if app.Site.requests.Load() != 0 || app.Site.browser.State()["running"] == true {
		t.Fatal("local query accessed the site or started the browser")
	}
}
