package gommet

import "testing"

func TestNestBEM(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "flat siblings to BEM",
			input: `.nav-item {
  border-bottom: 1px solid #ccc;
}

.nav-header {
  display: flex;
  cursor: pointer;
}`,
			want: `.nav {
  &__item {
    border-bottom: 1px solid #ccc;
  }

  &__header {
    display: flex;
    cursor: pointer;
  }
}`,
		},
		{
			name: "flat siblings with base rule",
			input: `.card {
  border: 1px solid #ccc;
  border-radius: 12px;
}

.card-title {
  font-size: 20px;
}

.card-body {
  padding: 16px;
}`,
			want: `.card {
  border: 1px solid #ccc;
  border-radius: 12px;

  &__title {
    font-size: 20px;
  }

  &__body {
    padding: 16px;
  }
}`,
		},
		{
			name: "rewrite &- to &__ inside block",
			input: `.panel {
  &-header {
    display: flex;
  }

  &-body {
    padding: 10px;
  }
}`,
			want: `.panel {
  &__header {
    display: flex;
  }

  &__body {
    padding: 10px;
  }
}`,
		},
		{
			name: "no common prefix",
			input: `.foo { color: red; }
.bar { color: blue; }`,
			want: "",
		},
		{
			name: "single rule no &-",
			input: `.nav { border: 1px solid #ccc; }`,
			want: "",
		},
		{
			name: "two levels deep keeps hyphen instead of double __",
			input: `.card-header-title {
  font-size: 20px;
}

.card-header-icon {
  color: blue;
}

.card-body {
  padding: 16px;
}`,
			want: `.card {
  &__header-title {
    font-size: 20px;
  }

  &__header-icon {
    color: blue;
  }

  &__body {
    padding: 16px;
  }
}`,
		},
		{
			name: "nested &- inside multi-segment block stays single __",
			input: `.card-header {
  &-title {
    font-size: 20px;
  }

  &-icon {
    color: blue;
  }
}`,
			want: `.card-header {
  &__title {
    font-size: 20px;
  }

  &__icon {
    color: blue;
  }
}`,
		},
		{
			name: "preserves &-- modifiers",
			input: `.tab {
  &-label {
    color: red;
  }

  &--active {
    color: blue;
  }
}`,
			want: `.tab {
  &__label {
    color: red;
  }

  &--active {
    color: blue;
  }
}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NestBEM(tt.input)
			if got != tt.want {
				t.Errorf("got:\n%s\n\nwant:\n%s", got, tt.want)
			}
		})
	}
}
