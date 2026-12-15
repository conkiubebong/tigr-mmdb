// Golden generator for tigr_mmdb tests (test tool only, not part of the module).
//
//	go run . gen  <outdir>                      generate the small test databases and their golden TSV
//	go run . real <file.mmdb> <rows> <out.tsv>  golden TSV for random addresses of an existing database
//
// The reader side is github.com/oschwald/maxminddb-golang/v2 (ISC). The test databases are written with
// github.com/maxmind/mmdbwriter (Apache-2.0 or MIT), which is used only here to produce input files.
//
// TSV columns: ip, error ("" or "ERR"), found (0/1), prefix bits, network is IPv6 (0/1), data offset, JSON.
package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"math/rand/v2"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"strings"

	"github.com/maxmind/mmdbwriter"
	"github.com/maxmind/mmdbwriter/mmdbtype"
	maxminddb "github.com/oschwald/maxminddb-golang/v2"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: gen <outdir> | real <file> <rows> <out.tsv>")
		os.Exit(2)
	}
	switch os.Args[1] {
	case "gen":
		must(gen(os.Args[2]))
	case "real":
		var rows int
		fmt.Sscan(os.Args[3], &rows)
		must(realTSV(os.Args[2], rows, os.Args[4]))
	default:
		os.Exit(2)
	}
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func canonical(v any) string {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return "ENCODE-ERROR " + err.Error()
	}
	return strings.TrimRight(b.String(), "\n")
}

func row(r *maxminddb.Reader, ip netip.Addr) string {
	res := r.Lookup(ip)
	if res.Err() != nil {
		return fmt.Sprintf("%s\tERR\t0\t0\t0\t-1\tnull", ip)
	}
	v6 := 0
	pfx := res.Prefix()
	if ip.Is4() && pfx.Addr().Is6() {
		v6 = 1
	}
	if !res.Found() {
		return fmt.Sprintf("%s\t\t0\t%d\t%d\t-1\tnull", ip, pfx.Bits(), v6)
	}
	var v any
	if err := res.Decode(&v); err != nil {
		return fmt.Sprintf("%s\tERR\t0\t0\t0\t-1\tnull", ip)
	}
	return fmt.Sprintf("%s\t\t1\t%d\t%d\t%d\t%s", ip, pfx.Bits(), v6, res.Offset(), canonical(v))
}

func writeRows(path string, r *maxminddb.Reader, ips []netip.Addr) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	w := bufio.NewWriter(f)
	for _, ip := range ips {
		if !ip.IsValid() {
			continue
		}
		fmt.Fprintln(w, row(r, ip))
	}
	return w.Flush()
}

func randV4(rng *rand.Rand) netip.Addr {
	var b [4]byte
	binary.BigEndian.PutUint32(b[:], rng.Uint32())
	return netip.AddrFrom4(b)
}

func randV6(rng *rand.Rand) netip.Addr {
	var b [16]byte
	binary.BigEndian.PutUint64(b[:8], rng.Uint64())
	binary.BigEndian.PutUint64(b[8:], rng.Uint64())
	switch rng.IntN(4) {
	case 0:
		b[0] = 0x20 | (b[0] & 0x1f)
	case 1: // IPv4-mapped
		for i := 0; i < 10; i++ {
			b[i] = 0
		}
		b[10], b[11] = 0xff, 0xff
	case 2: // IPv4-compatible
		for i := 0; i < 12; i++ {
			b[i] = 0
		}
	}
	return netip.AddrFrom16(b)
}

func edgeIPs() []netip.Addr {
	var out []netip.Addr
	for _, s := range []string{"0.0.0.0", "255.255.255.255", "1.1.1.1", "8.8.8.8", "127.0.0.1", "10.1.2.3",
		"::", "::1", "2002:808:808::", "64:ff9b::808:808", "::ffff:8.8.8.8", "::ffff:0:0", "::8.8.8.8",
		"2606:4700:4700::1111", "2001:db8::1", "fe80::1", "ffff:ffff:ffff:ffff:ffff:ffff:ffff:ffff"} {
		out = append(out, netip.MustParseAddr(s))
	}
	return out
}

func realTSV(path string, rows int, out string) error {
	r, err := maxminddb.Open(path)
	if err != nil {
		return err
	}
	defer r.Close()
	rng := rand.New(rand.NewPCG(7, 11))
	ips := edgeIPs()
	for len(ips) < rows {
		if rng.IntN(3) == 0 {
			ips = append(ips, randV6(rng))
		} else {
			ips = append(ips, randV4(rng))
		}
	}
	return writeRows(out, r, ips)
}

// ---------------------------------------------------------------------------------------------

func record(i int) mmdbtype.DataType {
	u128 := new(big.Int).Lsh(big.NewInt(1), 100)
	u128.Add(u128, big.NewInt(int64(i)))
	max64 := uint64(1<<64 - 1)
	long := strings.Repeat("x", 30+i) // crosses the 29 size boundary
	m := mmdbtype.Map{
		"name":     mmdbtype.String(fmt.Sprintf("net-%d", i)),
		"u16":      mmdbtype.Uint16(65535 - i),
		"u32":      mmdbtype.Uint32(4294967295 - uint32(i)),
		"u64":      mmdbtype.Uint64(max64 - uint64(i)),
		"u64small": mmdbtype.Uint64(uint64(i)),
		"u128":     (*mmdbtype.Uint128)(u128),
		"u128zero": (*mmdbtype.Uint128)(big.NewInt(0)),
		"i32":      mmdbtype.Int32(-2147483648 + int32(i)),
		"i32pos":   mmdbtype.Int32(int32(i)),
		"f64":      mmdbtype.Float64(3.141592653589793 * float64(i+1)),
		"f64tiny":  mmdbtype.Float64(1.5e-7 * float64(i+1)),
		"f64huge":  mmdbtype.Float64(1.25e22 * float64(i+1)),
		"f64whole": mmdbtype.Float64(float64(100 * (i + 1))),
		"f64neg":   mmdbtype.Float64(-0.1 * float64(i+1)),
		"f64zero":  mmdbtype.Float64(0),
		"f32":      mmdbtype.Float32(0.1 * float32(i+1)),
		"f32big":   mmdbtype.Float32(3.4028235e38),
		"f32tiny":  mmdbtype.Float32(1e-45),
		"f32e":     mmdbtype.Float32(1.17549435e-38),
		"bytes":    mmdbtype.Bytes([]byte{0, 1, 2, 255, byte(i)}),
		"bytes0":   mmdbtype.Bytes([]byte{}),
		"yes":      mmdbtype.Bool(true),
		"no":       mmdbtype.Bool(false),
		"unicode":  mmdbtype.String("héllo wörld 中文 \U0001F600    <&> \"q\" \\ \t \x01 \x7f"),
		"empty":    mmdbtype.String(""),
		"long":     mmdbtype.String(long),
		"list":     mmdbtype.Slice{mmdbtype.Uint16(1), mmdbtype.String("two"), mmdbtype.Slice{}, mmdbtype.Map{}},
		"nested": mmdbtype.Map{
			"a": mmdbtype.Map{"b": mmdbtype.Slice{mmdbtype.Map{"c": mmdbtype.Int32(-1)}}},
		},
	}
	if i == 998 {
		rng := rand.New(rand.NewPCG(5, 6))
		d64 := mmdbtype.Slice{}
		d32 := mmdbtype.Slice{}
		for len(d64) < 400 {
			f := math.Float64frombits(rng.Uint64())
			if len(d64)%5 == 0 {
				f = float64(rng.IntN(2000000)) / 1000 // short decimals
			}
			if math.IsNaN(f) || math.IsInf(f, 0) {
				continue
			}
			d64 = append(d64, mmdbtype.Float64(f))
		}
		for len(d32) < 400 {
			f := math.Float32frombits(rng.Uint32())
			if len(d32)%5 == 0 {
				f = float32(rng.IntN(2000000)) / 1000
			}
			if f != f || math.IsInf(float64(f), 0) {
				continue
			}
			d32 = append(d32, mmdbtype.Float32(f))
		}
		m["rnd64"] = d64
		m["rnd32"] = d32
	}
	if i == 999 {
		m["huge"] = mmdbtype.String(strings.Repeat("0123456789", 7000)) // size field with 3 extension bytes
		m["mid"] = mmdbtype.String(strings.Repeat("y", 400))            // size field with 2 extension bytes
	}
	return m
}

func mustCIDR(s string) *net.IPNet {
	_, n, err := net.ParseCIDR(s)
	if err != nil {
		panic(err)
	}
	return n
}

type spec struct {
	name    string
	ipv     int
	rec     int
	aliases bool
	nets    []string
	base    int
}

var v4nets = []string{"1.0.0.0/8", "1.2.0.0/16", "10.1.2.0/24", "192.0.2.128/25", "203.0.113.7/32",
	"128.0.0.0/2", "8.8.8.0/24", "0.0.0.0/8"}
var v6nets = []string{"2001:db8::/32", "2001:db8:1::/48", "::1/128", "fe80::/10", "2606:4700:4700::1111/128",
	"ff00::/8", "2a00::/12"}

func gen(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	specs := []spec{
		{"v4_24", 4, 24, false, v4nets, 0},
		{"v4_28", 4, 28, false, v4nets, 0},
		{"v4_32", 4, 32, false, v4nets, 0},
		{"v6_24", 6, 24, true, append(append([]string{}, v4nets...), v6nets...), 0},
		{"v6_28", 6, 28, true, append(append([]string{}, v4nets...), v6nets...), 0},
		{"v6_32", 6, 32, true, append(append([]string{}, v4nets...), v6nets...), 0},
		{"v6only_28", 6, 28, false, v6nets, 0}, // no IPv4 subtree: IPv4 queries report ::/n
		{"v6noalias_24", 6, 24, false, append(append([]string{}, v4nets...), v6nets...), 0},
		{"bigstr_24", 4, 24, false, []string{"9.9.9.0/24"}, 999},
		{"floats_28", 6, 28, true, []string{"7.7.7.0/24"}, 998},
	}
	for si, sp := range specs {
		w, err := mmdbwriter.New(mmdbwriter.Options{
			DatabaseType:            "Tigr-Test-" + sp.name,
			IPVersion:               sp.ipv,
			RecordSize:              sp.rec,
			IncludeReservedNetworks: true,
			DisableIPv4Aliasing:     !sp.aliases,
			Languages:               []string{"en", "vi"},
			Description:             map[string]string{"en": "Tigr test database " + sp.name, "vi": "Cơ sở dữ liệu thử"},
			BuildEpoch:              1700000000,
		})
		if err != nil {
			return err
		}
		for i, n := range sp.nets {
			if err := w.Insert(mustCIDR(n), record(i+sp.base)); err != nil {
				return fmt.Errorf("%s insert %s: %w", sp.name, n, err)
			}
		}
		path := filepath.Join(dir, sp.name+".mmdb")
		f, err := os.Create(path)
		if err != nil {
			return err
		}
		if _, err := w.WriteTo(f); err != nil {
			return err
		}
		f.Close()

		r, err := maxminddb.Open(path)
		if err != nil {
			return err
		}
		rng := rand.New(rand.NewPCG(uint64(si)+1, 99))
		ips := edgeIPs()
		for _, n := range sp.nets {
			p := netip.MustParsePrefix(n)
			ips = append(ips, p.Addr())
			// last address of the prefix and a few random inside
			for k := 0; k < 4; k++ {
				ips = append(ips, within(rng, p))
			}
			ips = append(ips, lastOf(p))
			ips = append(ips, neighbour(p, -1), neighbour(p, +1))
		}
		if sp.base != 0 {
			p := netip.MustParsePrefix(sp.nets[0])
			ips = []netip.Addr{p.Addr().Next(), p.Addr().Prev()}
		}
		for k := 0; k < 150 && sp.base == 0; k++ {
			ips = append(ips, randV4(rng))
		}
		for k := 0; k < 100 && sp.base == 0; k++ {
			ips = append(ips, randV6(rng))
		}
		if err := writeRows(filepath.Join(dir, sp.name+".tsv"), r, ips); err != nil {
			return err
		}
		r.Close()
	}
	return nil
}

func within(rng *rand.Rand, p netip.Prefix) netip.Addr {
	b := p.Addr().AsSlice()
	for i := p.Bits(); i < len(b)*8; i++ {
		if rng.IntN(2) == 1 {
			b[i/8] |= 1 << (7 - uint(i%8))
		} else {
			b[i/8] &^= 1 << (7 - uint(i%8))
		}
	}
	a, _ := netip.AddrFromSlice(b)
	return a
}

func lastOf(p netip.Prefix) netip.Addr {
	b := p.Addr().AsSlice()
	for i := p.Bits(); i < len(b)*8; i++ {
		b[i/8] |= 1 << (7 - uint(i%8))
	}
	a, _ := netip.AddrFromSlice(b)
	return a
}

func neighbour(p netip.Prefix, d int) netip.Addr {
	a := p.Addr()
	if d < 0 {
		return a.Prev()
	}
	return lastOf(p).Next()
}
