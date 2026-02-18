package gommet

import "testing"

func TestBEMifyHTML(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "basic template classes",
			input: `<div class="sidebar-nav">
  <ul class="sidebar-list">
    <li class="sidebar-list-item">
      <a class="sidebar-link">Home</a>
    </li>
  </ul>
</div>`,
			want: `<div class="sidebar__nav">
  <ul class="sidebar__list">
    <li class="sidebar__list-item">
      <a class="sidebar__link">Home</a>
    </li>
  </ul>
</div>`,
		},
		{
			name: "with dynamic expressions preserved",
			input: `<div class="toolbar-item ${isActive ? 'active' : ''}" data-id="${id}">
  <span class="toolbar-label">Label</span>
  <i class="toolbar-icon"></i>
</div>`,
			want: `<div class="toolbar__item ${isActive ? 'active' : ''}" data-id="${id}">
  <span class="toolbar__label">Label</span>
  <i class="toolbar__icon"></i>
</div>`,
		},
		{
			name: "no common prefix",
			input: `<div class="header-title">
  <span class="footer-link">nope</span>
</div>`,
			want: "",
		},
		{
			name: "single class only",
			input: `<div class="widget-title">solo</div>`,
			want: "",
		},
		{
			name: "multiple classes on one element",
			input: `<div class="modal-overlay">
  <div class="modal-content">
    <h2 class="modal-title">Hello</h2>
    <button class="modal-close">X</button>
  </div>
</div>`,
			want: `<div class="modal__overlay">
  <div class="modal__content">
    <h2 class="modal__title">Hello</h2>
    <button class="modal__close">X</button>
  </div>
</div>`,
		},
		{
			name: "preserves non-hyphenated classes",
			input: `<div class="dropdown-toggle active">
  <ul class="dropdown-menu">
    <li class="dropdown-item selected">Pick</li>
  </ul>
</div>`,
			want: `<div class="dropdown__toggle active">
  <ul class="dropdown__menu">
    <li class="dropdown__item selected">Pick</li>
  </ul>
</div>`,
		},
		{
			name: "mixed prefixes picks dominant",
			input: `<div class="panel-header">
  <span class="panel-title">
    <span class="step-number">1</span>
  </span>
  <i class="fas fa-chevron-down panel-icon"></i>
</div>
<div class="panel-body">
  <div class="panel-body-inner"></div>
</div>`,
			want: `<div class="panel__header">
  <span class="panel__title">
    <span class="step-number">1</span>
  </span>
  <i class="fas fa-chevron-down panel__icon"></i>
</div>
<div class="panel__body">
  <div class="panel__body-inner"></div>
</div>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := BEMifyHTML(tt.input)
			if got != tt.want {
				t.Errorf("got:\n%s\n\nwant:\n%s", got, tt.want)
			}
		})
	}
}
