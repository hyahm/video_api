package pkg

import "api/model"

// 图片解密
func DescryptImage(image []byte) []byte {
	length := len(image)
	new := make([]byte, 0, length-1)
	for i := 1; i < length; i++ {
		new = append(new, image[i]^image[0])
	}
	return new
}

// json 的格式
type UserImageStruct struct {
	Identifier string      `json:"identifier"`
	Rule       string      `json:"rule"`
	Filename   string      `json:"filename"`
	Image      model.Title `json:"image"`
	OverWrite  bool        `json:"overwrite"`
}
