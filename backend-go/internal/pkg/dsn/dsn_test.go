package dsn

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestServer(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "标准 DSN",
			input: "user:pass@tcp(localhost:3306)/mydb?charset=utf8mb4&parseTime=True",
			want:  "user:pass@tcp(localhost:3306)/?charset=utf8mb4&parseTime=True",
		},
		{
			name:  "无查询参数",
			input: "user:pass@tcp(localhost:3306)/mydb",
			want:  "user:pass@tcp(localhost:3306)/",
		},
		{
			name:  "无库名无参数",
			input: "user:pass@tcp(localhost:3306)/",
			want:  "user:pass@tcp(localhost:3306)/",
		},
		{
			name:  "无斜杠",
			input: "user:pass@tcp(localhost:3306)",
			want:  "user:pass@tcp(localhost:3306)",
		},
		{
			name:  "空字符串",
			input: "",
			want:  "",
		},
		{
			name:  "含多路径段",
			input: "user:pass@tcp(localhost:3306)/parent/child?opt=1",
			want:  "user:pass@tcp(localhost:3306)/parent/?opt=1",
		},
		{
			name:  "空库名带参数",
			input: "user:pass@tcp(localhost:3306)/?charset=utf8",
			want:  "user:pass@tcp(localhost:3306)/?charset=utf8",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Server(tc.input)
			if got != tc.want {
				t.Errorf("Server(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestDBName(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "标准 DSN",
			input: "user:pass@tcp(localhost:3306)/mydb?charset=utf8mb4",
			want:  "mydb",
		},
		{
			name:  "无查询参数",
			input: "user:pass@tcp(localhost:3306)/production_db",
			want:  "production_db",
		},
		{
			name:  "空库名",
			input: "user:pass@tcp(localhost:3306)/?charset=utf8",
			want:  "",
		},
		{
			name:  "仅斜杠",
			input: "user:pass@tcp(localhost:3306)/",
			want:  "",
		},
		{
			name:  "无斜杠",
			input: "user:pass@tcp(localhost:3306)",
			want:  "",
		},
		{
			name:  "空字符串",
			input: "",
			want:  "",
		},
		{
			name:  "库名含下划线和数字",
			input: "root:123@tcp(db:3306)/manufacturing_new_v2?parseTime=True",
			want:  "manufacturing_new_v2",
		},
		{
			name:  "多个查询参数",
			input: "u:p@tcp(h:3306)/mydb?a=1&b=2&c=3",
			want:  "mydb",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := DBName(tc.input)
			if got != tc.want {
				t.Errorf("DBName(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestMustDBName(t *testing.T) {
	t.Run("有效 DSN 返回库名", func(t *testing.T) {
		name := MustDBName("user:pass@tcp(localhost:3306)/mydb?charset=utf8")
		if name != "mydb" {
			t.Errorf("MustDBName() = %q, want %q", name, "mydb")
		}
	})

	t.Run("无效 DSN 触发 panic", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Error("MustDBName should panic for empty DB name")
			}
		}()
		MustDBName("user:pass@tcp(localhost:3306)/")
	})

	t.Run("空字符串触发 panic", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Error("MustDBName should panic for empty input")
			}
		}()
		MustDBName("")
	})
}

func TestReadDSNFromFile(t *testing.T) {
	t.Run("正常读取 DB_DSN", func(t *testing.T) {
		dir := t.TempDir()
		envFile := filepath.Join(dir, ".env")
		content := `# comment line
DB_HOST=localhost
DB_DSN=user:pass@tcp(localhost:3306)/mydb?charset=utf8
DB_USER=root
`
		if err := os.WriteFile(envFile, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}

		got := readDSNFromFile(envFile)
		want := "user:pass@tcp(localhost:3306)/mydb?charset=utf8"
		if got != want {
			t.Errorf("readDSNFromFile() = %q, want %q", got, want)
		}
	})

	t.Run("带引号的 DSN", func(t *testing.T) {
		dir := t.TempDir()
		envFile := filepath.Join(dir, ".env")
		content := `DB_DSN="user:pass@tcp(localhost:3306)/mydb"`
		if err := os.WriteFile(envFile, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}

		got := readDSNFromFile(envFile)
		want := "user:pass@tcp(localhost:3306)/mydb"
		if got != want {
			t.Errorf("readDSNFromFile() = %q, want %q", got, want)
		}
	})

	t.Run("带单引号的 DSN", func(t *testing.T) {
		dir := t.TempDir()
		envFile := filepath.Join(dir, ".env")
		content := "DB_DSN='user:pass@tcp(localhost:3306)/mydb'"
		if err := os.WriteFile(envFile, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}

		got := readDSNFromFile(envFile)
		want := "user:pass@tcp(localhost:3306)/mydb"
		if got != want {
			t.Errorf("readDSNFromFile() = %q, want %q", got, want)
		}
	})

	t.Run("文件不存在返回空", func(t *testing.T) {
		got := readDSNFromFile("/nonexistent/path/.env")
		if got != "" {
			t.Errorf("readDSNFromFile(nonexistent) = %q, want empty", got)
		}
	})

	t.Run("无 DB_DSN 的文件返回空", func(t *testing.T) {
		dir := t.TempDir()
		envFile := filepath.Join(dir, ".env")
		content := "DB_HOST=localhost\nDB_USER=root\n"
		if err := os.WriteFile(envFile, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}

		got := readDSNFromFile(envFile)
		if got != "" {
			t.Errorf("readDSNFromFile() = %q, want empty", got)
		}
	})

	t.Run("空文件返回空", func(t *testing.T) {
		dir := t.TempDir()
		envFile := filepath.Join(dir, ".env")
		if err := os.WriteFile(envFile, []byte(""), 0644); err != nil {
			t.Fatal(err)
		}

		got := readDSNFromFile(envFile)
		if got != "" {
			t.Errorf("readDSNFromFile(empty) = %q, want empty", got)
		}
	})

	t.Run("DB_DSN 前后有空格（前缀空格被跳过）", func(t *testing.T) {
		dir := t.TempDir()
		envFile := filepath.Join(dir, ".env")
		content := "  DB_DSN  =  user:pass@tcp(h:3306)/db  \n"
		if err := os.WriteFile(envFile, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}

		got := readDSNFromFile(envFile)
		if got != "" {
			t.Errorf("readDSNFromFile() = %q, want empty (leading spaces not stripped before HasPrefix check)", got)
		}
	})

	t.Run("注释掉的 DB_DSN 被忽略", func(t *testing.T) {
		dir := t.TempDir()
		envFile := filepath.Join(dir, ".env")
		content := "# DB_DSN=should_be_ignored\nDB_DSN=actual_dsn\n"
		if err := os.WriteFile(envFile, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}

		got := readDSNFromFile(envFile)
		if got != "actual_dsn" {
			t.Errorf("readDSNFromFile() = %q, want %q", got, "actual_dsn")
		}
		if strings.Contains(got, "should_be_ignored") {
			t.Error("commented DB_DSN should be ignored")
		}
	})

	t.Run("DB_DSN_PREFIX 不匹配", func(t *testing.T) {
		dir := t.TempDir()
		envFile := filepath.Join(dir, ".env")
		content := "DB_DSN_HOST=localhost\n"
		if err := os.WriteFile(envFile, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}

		got := readDSNFromFile(envFile)
		if got != "" {
			t.Errorf("readDSNFromFile() = %q, want empty (DB_DSN_HOST should not match)", got)
		}
	})
}

func TestServer_DBName_RoundTrip(t *testing.T) {
	original := "user:pass@tcp(localhost:3306)/mydb?charset=utf8&parseTime=True"

	serverDSN := Server(original)
	dbName := DBName(original)

	if dbName != "mydb" {
		t.Errorf("DBName() = %q, want %q", dbName, "mydb")
	}

	if !strings.HasPrefix(serverDSN, "user:pass@tcp(localhost:3306)/?") {
		t.Errorf("Server() = %q, unexpected format", serverDSN)
	}

	if !strings.Contains(serverDSN, "charset=utf8") {
		t.Error("Server() should preserve query params")
	}
}
