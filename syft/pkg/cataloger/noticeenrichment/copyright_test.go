package noticeenrichment

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_extractCopyrightLines(t *testing.T) {
	text := `MIT License

Copyright (c) Apple Inc.

Permission is hereby granted`
	got := extractCopyrightLines(text)
	require.Equal(t, "Copyright (c) Apple Inc.", got)
}

func Test_extractCopyrightLines_multiple(t *testing.T) {
	text := `Copyright 2020 Foo
Copyright 2021 Bar
Permission is hereby granted`
	got := extractCopyrightLines(text)
	require.Equal(t, "Copyright 2020 Foo; Copyright 2021 Bar", got)
}

func Test_looksLikeCopyrightLine(t *testing.T) {
	require.True(t, looksLikeCopyrightLine("© Acme"))
	require.True(t, looksLikeCopyrightLine("Copyright (c) 2007 Free Software Foundation, Inc."))
	require.False(t, looksLikeCopyrightLine("Permission is hereby granted"))
	require.False(t, looksLikeCopyrightLine("The above copyright notice and this permission notice"))
	require.False(t, looksLikeCopyrightLine("AUTHORS OR COPYRIGHT HOLDERS BE LIABLE"))
	require.False(t, looksLikeCopyrightLine("copyright on the Program, and are irrevocable provided the stated"))
	require.False(t, looksLikeCopyrightLine("copyright holder, and you cure the violation prior to 30 days after"))
}

func Test_extractCopyrightLines_gplBoilerplateExcluded(t *testing.T) {
	text := `Copyright (C) 2007 Free Software Foundation, Inc. <https://fsf.org/>
copyright on the Program, and are irrevocable provided the stated
copyright holder, and you cure the violation prior to 30 days after
Copyright (C) <year>  <name of author>`
	got := extractCopyrightLines(text)
	require.Equal(t, "Copyright (C) 2007 Free Software Foundation, Inc. <https://fsf.org/>; Copyright (C) <year>  <name of author>", got)
}

func Test_extractCopyrightLines_gplAppendixMarkerPrefersAuthorLine(t *testing.T) {
	text := `Copyright (C) 2007 Free Software Foundation, Inc. <https://fsf.org/>
    <one line to give the program's name and a brief idea of what it does.>
    Copyright (C) 2024  Koutarou Ishikawa
    This program is free software`
	got := extractCopyrightLines(text)
	require.Equal(t, "Copyright (C) 2024  Koutarou Ishikawa", got)
}

func Test_extractCopyrightLines_s2jAboutWindowLicenseFixture(t *testing.T) {
	path := filepath.Join("testdata", "licenses", "s2j-about-window-LICENSE")
	raw, err := os.ReadFile(path)
	require.NoError(t, err)
	got := extractCopyrightLines(string(raw))
	require.Equal(t, "Copyright (C) 2024  Koutarou Ishikawa", got)
}

func Test_isCopyrightPlaceholderLine(t *testing.T) {
	require.True(t, isCopyrightPlaceholderLine("Copyright (C) <year>  <name of author>"))
	require.False(t, isCopyrightPlaceholderLine("Copyright (C) 2024  Koutarou Ishikawa"))
}

func Test_isFilledGplAppendixCopyrightLine_requiresFourDigitYear(t *testing.T) {
	require.True(t, isFilledGplAppendixCopyrightLine("Copyright (C) 2024  Example"))
	require.False(t, isFilledGplAppendixCopyrightLine("Copyright (C) <year>  <name of author>"))
}
