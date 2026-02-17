package gommet

import "testing"

func TestNestBySuffix(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name: "basic two siblings",
			input: `.product-title {
  font-size: 28px;
  font-weight: 700;
}

.product-subtitle {
  color: #6c757d;
  font-size: 16px;
}`,
			want: `.product {
  &-title {
    font-size: 28px;
    font-weight: 700;
  }

  &-subtitle {
    color: #6c757d;
    font-size: 16px;
  }
}`,
		},
		{
			name: "with base rule",
			input: `.textbox {
  display: flex;
}

.textbox-title {
  font-size: 16px;
}

.textbox-subtitle {
  font-size: 14px;
}`,
			want: `.textbox {
  display: flex;

  &-title {
    font-size: 16px;
  }

  &-subtitle {
    font-size: 14px;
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
			name: "single rule",
			input: `.product-title { font-size: 28px; }`,
			want: "",
		},
		{
			name: "three siblings",
			input: `.imagebox-title {
  font-size: 14px;
}

.imagebox-price {
  font-size: 13px;
}

.imagebox-image {
  width: 100%;
}`,
			want: `.imagebox {
  &-title {
    font-size: 14px;
  }

  &-price {
    font-size: 13px;
  }

  &-image {
    width: 100%;
  }
}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NestBySuffix(tt.input)
			if got != tt.want {
				t.Errorf("got:\n%s\n\nwant:\n%s", got, tt.want)
			}
		})
	}
}
