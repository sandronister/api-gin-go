package dto

type Student struct {
	ID   uint   `json:"id"`
	Name string `json:"name" binding:"required"`
	CPF  string `json:"cpf" binding:"required,len=11,numeric"`
	RG   string `json:"rg" binding:"required,len=9,numeric"`
}
