package model

type DefaultResource struct {
	ID         int64 `json:"id" db:"id,default"`
	ResourceID int64 `json:"resource_id" db:"resource_id,default"`
}

func GetDefaultResourceID() (int64, error) {
	var resourceID int64
	err := DB.GetOne("select resource_id from defaultresource").Scan(&resourceID)
	return resourceID, err
}

func SetDefaultResource(id interface{}) error {
	var count int
	err := DB.GetOne("select count(id) from defaultresource").Scan(&count)
	if err != nil {
		return err
	}
	if count == 0 {
		result := DB.Insert("insert into defaultresource(resource_id) values(?)", id)
		return result.Err
	} else {
		result := DB.Update("update defaultresource set resource_id=?", id)
		return result.Err
	}

}
