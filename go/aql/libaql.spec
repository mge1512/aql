# pcd-spec-sha256: 5b571ff4c9f706301edc911e62c936badb3abde9c910bb1babf4abb79a93d638
#
# RPM package of libaql, the Go binding github.com/mge1512/aql/go/aql.
# The source is the tarball of "make dist": specification/libaql.spec.md
# and go/aql/ below the directory libaql-VERSION.

%global goipath github.com/mge1512/aql/go/aql
%{!?go_contribsrcdir: %global go_contribsrcdir %{_datadir}/go/contrib/src}

Name:           libaql
Version:        0.8.0
Release:        0
Summary:        Front end of the AQL query language
License:        MIT
URL:            https://github.com/mge1512/aql
Source0:        %{name}-%{version}.tar.gz
BuildArch:      noarch
BuildRequires:  go >= 1.24
BuildRequires:  lemongrass = 0.1.1
BuildRequires:  re2c = 4.6

%description
libaql reads the statements of AQL, the API Query Language, a small SQL
dialect for MCP servers. A language model reads with SELECT and DESCRIBE,
and it changes one record with INSERT, UPDATE or DELETE.

%package -n golang-github-mge1512-aql-go-aql-devel
Summary:        Front end of the AQL query language (Go source)
BuildArch:      noarch

%description -n golang-github-mge1512-aql-go-aql-devel
libaql reads the statements of AQL, the API Query Language, a small SQL
dialect for MCP servers. It returns the statement, or an error whose
message says what to write instead. This package has the Go source of the
module %{goipath}, for the build of the servers that use it.

%prep
%autosetup -n %{name}-%{version}

%build
# Offline and unprivileged: the Go caches stay in the build tree.
export GOCACHE=$PWD/.gocache GOPATH=$PWD/.gopath GOTOOLCHAIN=local GOPROXY=off GOFLAGS=-mod=mod
make -C go/aql build

%check
export GOCACHE=$PWD/.gocache GOPATH=$PWD/.gopath GOTOOLCHAIN=local GOPROXY=off GOFLAGS=-mod=mod
make -C go/aql test

%install
install -d %{buildroot}%{go_contribsrcdir}/%{goipath}
cd go/aql
install -m 0644 go.mod VERSION $(ls *.go | grep -v '_test\.go$') \
  %{buildroot}%{go_contribsrcdir}/%{goipath}/

%files -n golang-github-mge1512-aql-go-aql-devel
%license go/aql/LICENSE
%doc go/aql/README.md
%{go_contribsrcdir}/%{goipath}

%changelog
