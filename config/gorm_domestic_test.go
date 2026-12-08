// Copyright (C) 2026 Kumo inc. and its affiliates. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//

package config

import "testing"

func TestDmDsn(t *testing.T) {
	config := Dm{GeneralDB: GeneralDB{
		Path:     "127.0.0.1",
		Port:     "5236",
		Dbname:   "KMA",
		Username: "SYSDBA",
		Password: "p@ss:word",
		Config:   "autoCommit=true",
	}}

	want := "dm://SYSDBA:p%40ss%3Aword@127.0.0.1:5236?schema=KMA&autoCommit=true"
	if got := config.Dsn(); got != want {
		t.Fatalf("Dm.Dsn() = %q, want %q", got, want)
	}
}

func TestKingbaseDsn(t *testing.T) {
	config := Kingbase{GeneralDB: GeneralDB{
		Path:     "127.0.0.1",
		Port:     "54321",
		Dbname:   "kma",
		Username: "system",
		Password: "p@ss:word",
		Config:   "sslmode=disable",
	}}

	want := "kingbase://system:p%40ss%3Aword@127.0.0.1:54321/kma?sslmode=disable"
	if got := config.Dsn(); got != want {
		t.Fatalf("Kingbase.Dsn() = %q, want %q", got, want)
	}
}
