// service.go
package employee

import "errors"

type Service interface {
	Create(req *Employee) error
	GetByID(id uint) (*EmployeeResponse, error)
	GetAll() ([]EmployeeResponse, error)
	Update(id uint, req *Employee) error
	Delete(id uint) error
}

type service struct {
	repo Repository
	iam  IAMClient
}

func NewService(r Repository, iam IAMClient) Service {
	return &service{r, iam}
}

func (s *service) Create(req *Employee) error {

	// validasi user exists
	_, err := s.iam.GetUserByID(req.UserID)
	if err != nil {
		return errors.New("invalid user_id")
	}

	return s.repo.Create(req)
}

func (s *service) GetByID(id uint) (*EmployeeResponse, error) {

	emp, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	user, err := s.iam.GetUserByID(emp.UserID)
	if err != nil {
		return nil, err
	}

	return mapToResponse(emp, user), nil
}

func (s *service) GetAll() ([]EmployeeResponse, error) {

	employees, err := s.repo.GetAll()
	if err != nil {
		return nil, err
	}

	var responses []EmployeeResponse

	for _, emp := range employees {
		user, err := s.iam.GetUserByID(emp.UserID)
		if err != nil {
			continue
		}
		responses = append(responses, *mapToResponse(&emp, user))
	}

	return responses, nil
}

func (s *service) Update(id uint, req *Employee) error {

	emp, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	emp.Name = req.Name
	emp.Phone = req.Phone
	emp.MaritalStatus = req.MaritalStatus

	return s.repo.Update(emp)
}

func (s *service) Delete(id uint) error {
	return s.repo.Delete(id)
}

func mapToResponse(emp *Employee, user *UserDTO) *EmployeeResponse {
	return &EmployeeResponse{
		ID:               emp.ID,
		EmployeeNumber:   emp.EmployeeNumber,
		Name:             emp.Name,
		EmploymentStatus: emp.EmploymentStatus,
		JoinDate:         emp.JoinDate,
		User:             *user,
	}
}