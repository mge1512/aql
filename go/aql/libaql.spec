# pcd-spec-sha256: 646f63f396b127558567d5d1585201feb780a75f3637006b248a919068fa5e65
#
# spec file for libaql, the Go binding of libaql.spec.md
#
# Copyright (c) 2026 Matthias G. Eckermann <mge@mailbox.org>
# SPDX-License-Identifier: MIT

%global goipath github.com/mge1512/aql/go/aql
%global godest  %{_datadir}/gocode/src/%{goipath}

Name:           libaql
Version:        0.7.0
Release:        0
Summary:        Front end of the AQL query language
License:        MIT
URL:            https://github.com/mge1512/aql
Source0:        %{name}-%{version}.tar.gz
BuildArch:      noarch
BuildRequires:  golang(API) >= 1.24
BuildRequires:  lemongrass = 0.1.1
BuildRequires:  make
BuildRequires:  re2c = 4.6

%description
libaql reads AQL (API Query Language), a small SQL dialect that an MCP
server offers as its interface to the data behind an API. It returns a
statement, or a syntax error whose message says what to write instead.

%package -n golang-github-mge1512-aql-devel
Summary:        Go source of libaql
Provides:       golang(%{goipath}) = %{version}

%description -n golang-github-mge1512-aql-devel
libaql reads AQL (API Query Language), a small SQL dialect that an MCP
server offers as its interface to the data behind an API.

This package has the Go source of the library, for the build of servers
that use it. It uses the Go standard library only.

%prep
%autosetup -p1

%build
export GOTOOLCHAIN=local GOFLAGS=-mod=mod GOPROXY=off
export GOCACHE=%{_builddir}/%{name}-%{version}/.gocache
export GOPATH=%{_builddir}/%{name}-%{version}/.gopath
make -C go/aql build LEMONGRASS_TEMPLATE=%{_datadir}/lemongrass/lempar.go

%check
export GOTOOLCHAIN=local GOFLAGS=-mod=mod GOPROXY=off
export GOCACHE=%{_builddir}/%{name}-%{version}/.gocache
export GOPATH=%{_builddir}/%{name}-%{version}/.gopath
make -C go/aql test LEMONGRASS_TEMPLATE=%{_datadir}/lemongrass/lempar.go

%install
install -d %{buildroot}%{godest}
install -m 0644 go/aql/go.mod go/aql/VERSION %{buildroot}%{godest}/
install -m 0644 go/aql/*.go go/aql/grammar.y go/aql/lexer.re go/aql/tokens.re %{buildroot}%{godest}/

%files -n golang-github-mge1512-aql-devel
%license go/aql/LICENSE
%doc go/aql/README.md
%dir %{_datadir}/gocode
%dir %{_datadir}/gocode/src
%dir %{_datadir}/gocode/src/github.com
%dir %{_datadir}/gocode/src/github.com/mge1512
%dir %{_datadir}/gocode/src/github.com/mge1512/aql
%dir %{_datadir}/gocode/src/github.com/mge1512/aql/go
%{godest}

%changelog
