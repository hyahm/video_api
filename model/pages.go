package model

import "github.com/hyahm/golog"

type Pages struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func GetAllPages() ([]*Pages, error) {
	pages := make([]*Pages, 0)
	rows, err := DB.GetRows("select id, name from pages")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		page := &Pages{}
		err = rows.Scan(&page.ID, &page.Name)
		if err != nil {
			golog.Error(err)
			continue
		}
		pages = append(pages, page)
	}
	return pages, nil
}

func GetAllPagesForMap() (map[int64]*Pages, error) {
	pages := make(map[int64]*Pages)
	rows, err := DB.GetRows("select id, name from pages")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		page := &Pages{}
		err = rows.Scan(&page.ID, &page.Name)
		if err != nil {
			golog.Error(err)
			continue
		}
		pages[page.ID] = page
	}
	return pages, nil
}
