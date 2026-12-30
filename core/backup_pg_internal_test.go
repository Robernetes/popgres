package core

import "testing"

func TestHasPolicyEntries(t *testing.T) {
	t.Parallel()

	scenarios := []struct {
		name     string
		list     string
		expected bool
	}{
		{"empty", "", false},
		{
			"without policies",
			";\n; Archive created at 2026-10-26\n3; 3079 16386 EXTENSION - vector \n215; 1259 16400 TABLE public posts app\n",
			false,
		},
		{
			"policy name in another entry",
			"215; 1259 16400 TABLE public POLICY app\n",
			false,
		},
		{
			"with policies",
			"215; 1259 16400 TABLE public posts app\n5012; 3256 17201 POLICY public posts rls_list app\n",
			true,
		},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			if v := hasPolicyEntries(s.list); v != s.expected {
				t.Fatalf("Expected %v, got %v", s.expected, v)
			}
		})
	}
}

func TestPgToolConnection(t *testing.T) {
	t.Parallel()

	scenarios := []struct {
		name             string
		dsn              string
		expectedDSN      string
		expectedPassword string
	}{
		{"url without password", "postgres://user@localhost/db?sslmode=disable", "postgres://user@localhost/db?sslmode=disable", ""},
		{"url user password", "postgres://user:p%40ss@localhost/db?sslmode=disable", "postgres://user@localhost/db?sslmode=disable", "p@ss"},
		{
			"url password param",
			"postgres://user@localhost/db?options=-c%20a%3Db&password=p%40ss&sslmode=disable",
			"postgres://user@localhost/db?options=-c%20a%3Db&sslmode=disable",
			"p@ss",
		},
		{"url both passwords", "postgres://user:first@localhost/db?password=last", "postgres://user@localhost/db", "last"},
		{"keywords", "host=localhost password='p ss' dbname=db", "host=localhost  dbname=db", "p ss"},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			dsn, password, err := pgToolConnection(s.dsn)
			if err != nil {
				t.Fatal(err)
			}
			if dsn != s.expectedDSN {
				t.Errorf("Expected dsn %q, got %q", s.expectedDSN, dsn)
			}
			if password != s.expectedPassword {
				t.Errorf("Expected password %q, got %q", s.expectedPassword, password)
			}
		})
	}
}
