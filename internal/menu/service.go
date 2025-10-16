package menu

type Service struct{ repo *Repository }

func NewService(r *Repository) *Service { return &Service{repo: r} }

func (s *Service) Create(m *Menu) error            { return s.repo.Create(m) }
func (s *Service) Update(m *Menu) error            { return s.repo.Update(m) }
func (s *Service) Delete(id uint) error            { return s.repo.Delete(id) }
func (s *Service) FindByID(id uint) (*Menu, error) { return s.repo.FindByID(id) }
func (s *Service) List() ([]Menu, error)           { return s.repo.List() }

type MenuNode struct {
	Menu
	Children []MenuNode `json:"children"`
}

func (s *Service) BuildTree(rows []Menu) []MenuNode {
	idToNode := map[uint]*MenuNode{}
	var rootPtrs []*MenuNode
	// Create stable nodes and map by ID
	for i := range rows {
		m := rows[i]
		n := &MenuNode{Menu: m, Children: make([]MenuNode, 0)}
		idToNode[m.ID] = n
		if m.ParentID == nil {
			rootPtrs = append(rootPtrs, n)
		}
	}
	// Link children to their parents
	for _, n := range idToNode {
		if n.ParentID != nil {
			if p := idToNode[*n.ParentID]; p != nil {
				p.Children = append(p.Children, *&MenuNode{Menu: n.Menu})
			}
		}
	}
	// Return roots as values (ensure non-nil children slices)
	roots := make([]MenuNode, 0, len(rootPtrs))
	for _, rp := range rootPtrs {
		roots = append(roots, *rp)
	}
	return roots
}
