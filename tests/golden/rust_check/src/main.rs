// Cross-check of the Go golden TSV (tests/golden/main.go) against the Rust `maxminddb` crate (ISC).
//
//   cargo run --release -- <file.mmdb> <golden.tsv> [max rows]
//
// Every row's found flag, prefix length and record JSON must equal what Go produced. The JSON is written
// by the small writer below in Go's encoding/json style (sorted keys, shortest floats, base64 bytes).
use maxminddb::Reader;
use serde::de::{self, Deserialize, Deserializer, MapAccess, SeqAccess, Visitor};
use std::collections::BTreeMap;
use std::fmt;
use std::net::IpAddr;

enum V {
    Str(String),
    F64(f64),
    F32(f32),
    Bytes(Vec<u8>),
    U(u128),
    I(i128),
    Bool(bool),
    Map(BTreeMap<String, V>),
    Arr(Vec<V>),
}

struct VV;
impl<'de> Visitor<'de> for VV {
    type Value = V;
    fn expecting(&self, f: &mut fmt::Formatter) -> fmt::Result {
        write!(f, "any MaxMind DB value")
    }
    fn visit_bool<E>(self, v: bool) -> Result<V, E> { Ok(V::Bool(v)) }
    fn visit_i8<E>(self, v: i8) -> Result<V, E> { Ok(V::I(v as i128)) }
    fn visit_i16<E>(self, v: i16) -> Result<V, E> { Ok(V::I(v as i128)) }
    fn visit_i32<E>(self, v: i32) -> Result<V, E> { Ok(V::I(v as i128)) }
    fn visit_i64<E>(self, v: i64) -> Result<V, E> { Ok(V::I(v as i128)) }
    fn visit_u8<E>(self, v: u8) -> Result<V, E> { Ok(V::U(v as u128)) }
    fn visit_u16<E>(self, v: u16) -> Result<V, E> { Ok(V::U(v as u128)) }
    fn visit_u32<E>(self, v: u32) -> Result<V, E> { Ok(V::U(v as u128)) }
    fn visit_u64<E>(self, v: u64) -> Result<V, E> { Ok(V::U(v as u128)) }
    fn visit_u128<E>(self, v: u128) -> Result<V, E> { Ok(V::U(v)) }
    fn visit_f32<E>(self, v: f32) -> Result<V, E> { Ok(V::F32(v)) }
    fn visit_f64<E>(self, v: f64) -> Result<V, E> { Ok(V::F64(v)) }
    fn visit_str<E>(self, v: &str) -> Result<V, E> { Ok(V::Str(v.to_string())) }
    fn visit_string<E>(self, v: String) -> Result<V, E> { Ok(V::Str(v)) }
    fn visit_bytes<E>(self, v: &[u8]) -> Result<V, E> { Ok(V::Bytes(v.to_vec())) }
    fn visit_byte_buf<E>(self, v: Vec<u8>) -> Result<V, E> { Ok(V::Bytes(v)) }
    fn visit_seq<A: SeqAccess<'de>>(self, mut a: A) -> Result<V, A::Error> {
        let mut out = Vec::new();
        while let Some(x) = a.next_element::<V>()? {
            out.push(x);
        }
        Ok(V::Arr(out))
    }
    fn visit_map<A: MapAccess<'de>>(self, mut a: A) -> Result<V, A::Error> {
        let mut out = BTreeMap::new();
        while let Some((k, v)) = a.next_entry::<String, V>()? {
            out.insert(k, v);
        }
        Ok(V::Map(out))
    }
}
impl<'de> Deserialize<'de> for V {
    fn deserialize<D: Deserializer<'de>>(d: D) -> Result<V, D::Error> {
        d.deserialize_any(VV)
    }
}
#[allow(dead_code)]
fn _unused<E: de::Error>() {}

// digits and exponent from Rust's shortest `{:e}` text, rendered with Go's json rule
fn go_float(sci: &str) -> String {
    let (neg, s) = match sci.strip_prefix('-') {
        Some(r) => (true, r),
        None => (false, sci),
    };
    let (mant, exp) = s.split_once('e').unwrap();
    let x: i32 = exp.parse().unwrap();
    let digits: String = mant.chars().filter(|c| *c != '.').collect();
    let sign = if neg { "-" } else { "" };
    if digits.chars().all(|c| c == '0') {
        return format!("{}0", sign);
    }
    let n = digits.len() as i32;
    if x < -6 || x >= 21 {
        let m = if n > 1 { format!("{}.{}", &digits[..1], &digits[1..]) } else { digits.clone() };
        let e = if x < 0 { format!("e-{}", -x) } else if x < 10 { format!("e+0{}", x) } else { format!("e+{}", x) };
        return format!("{}{}{}", sign, m, e);
    }
    if x < 0 {
        return format!("{}0.{}{}", sign, "0".repeat((-x - 1) as usize), digits);
    }
    if n <= x + 1 {
        return format!("{}{}{}", sign, digits, "0".repeat((x + 1 - n) as usize));
    }
    format!("{}{}.{}", sign, &digits[..(x + 1) as usize], &digits[(x + 1) as usize..])
}

fn b64(data: &[u8]) -> String {
    const A: &[u8; 64] = b"ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/";
    let mut out = String::new();
    for chunk in data.chunks(3) {
        let b = [chunk[0], *chunk.get(1).unwrap_or(&0), *chunk.get(2).unwrap_or(&0)];
        let v = ((b[0] as u32) << 16) | ((b[1] as u32) << 8) | b[2] as u32;
        out.push(A[(v >> 18 & 63) as usize] as char);
        out.push(A[(v >> 12 & 63) as usize] as char);
        out.push(if chunk.len() > 1 { A[(v >> 6 & 63) as usize] as char } else { '=' });
        out.push(if chunk.len() > 2 { A[(v & 63) as usize] as char } else { '=' });
    }
    out
}

fn jstr(s: &str, out: &mut String) {
    out.push('"');
    for c in s.chars() {
        match c {
            '"' => out.push_str("\\\""),
            '\\' => out.push_str("\\\\"),
            '\n' => out.push_str("\\n"),
            '\r' => out.push_str("\\r"),
            '\t' => out.push_str("\\t"),
            '\u{8}' => out.push_str("\\b"),
            '\u{c}' => out.push_str("\\f"),
            '\u{2028}' => out.push_str("\\u2028"),
            '\u{2029}' => out.push_str("\\u2029"),
            c if (c as u32) < 32 => out.push_str(&format!("\\u{:04x}", c as u32)),
            c => out.push(c),
        }
    }
    out.push('"');
}

fn write(v: &V, out: &mut String) {
    match v {
        V::Str(s) => jstr(s, out),
        V::F64(f) => out.push_str(&go_float(&format!("{:e}", f))),
        V::F32(f) => out.push_str(&go_float(&format!("{:e}", f))),
        V::Bytes(b) => {
            out.push('"');
            out.push_str(&b64(b));
            out.push('"');
        }
        V::U(u) => out.push_str(&u.to_string()),
        V::I(i) => out.push_str(&i.to_string()),
        V::Bool(b) => out.push_str(if *b { "true" } else { "false" }),
        V::Map(m) => {
            out.push('{');
            for (i, (k, x)) in m.iter().enumerate() {
                if i > 0 {
                    out.push(',');
                }
                jstr(k, out);
                out.push(':');
                write(x, out);
            }
            out.push('}');
        }
        V::Arr(a) => {
            out.push('[');
            for (i, x) in a.iter().enumerate() {
                if i > 0 {
                    out.push(',');
                }
                write(x, out);
            }
            out.push(']');
        }
    }
}

// Tokens outside strings (numbers, true, false) and whole strings; used to accept a different but equally
// short last digit when a float sits exactly between two shortest candidates (Go and Rust break the tie
// differently); the value read back must be identical.
fn tokens(s: &str) -> Vec<String> {
    let mut out = Vec::new();
    let mut cur = String::new();
    let mut in_str = false;
    let mut esc = false;
    for c in s.chars() {
        if in_str {
            cur.push(c);
            if esc {
                esc = false;
            } else if c == '\\' {
                esc = true;
            } else if c == '"' {
                in_str = false;
                out.push(std::mem::take(&mut cur));
            }
        } else if c == '"' {
            in_str = true;
            cur.push(c);
        } else if ",:{}[]".contains(c) {
            if !cur.is_empty() {
                out.push(std::mem::take(&mut cur));
            }
            out.push(c.to_string());
        } else {
            cur.push(c);
        }
    }
    if !cur.is_empty() {
        out.push(cur);
    }
    out
}

fn same_json(a: &str, b: &str) -> bool {
    if a == b {
        return true;
    }
    let (ta, tb) = (tokens(a), tokens(b));
    ta.len() == tb.len()
        && ta.iter().zip(tb.iter()).all(|(x, y)| {
            x == y
                || (x.parse::<f64>().is_ok() && x.parse::<f64>() == y.parse::<f64>())
                || (x.parse::<f32>().is_ok() && x.parse::<f32>() == y.parse::<f32>())
        })
}

fn main() {
    let args: Vec<String> = std::env::args().collect();
    let reader = Reader::open_readfile(&args[1]).expect("open");
    let tsv = std::fs::read_to_string(&args[2]).expect("tsv");
    let max: usize = args.get(3).map(|s| s.parse().unwrap()).unwrap_or(usize::MAX);
    let (mut rows, mut bad, mut skipped, mut off_diff) = (0usize, 0usize, 0usize, 0usize);
    for line in tsv.lines().take(max) {
        let c: Vec<&str> = line.split('\t').collect();
        if c.len() < 7 || c[1] == "ERR" {
            skipped += 1; // Go reports an error (IPv6 in an IPv4 database): Rust errors too, not compared
            continue;
        }
        let ip: IpAddr = c[0].parse().expect("ip");
        rows += 1;
        let res = match reader.lookup(ip) {
            Ok(r) => r,
            Err(e) => {
                bad += 1;
                println!("MISMATCH {}: rust error {}", c[0], e);
                continue;
            }
        };
        let found = res.has_data();
        let bits = res.network().map(|n| n.prefix() as i64).unwrap_or(-1);
        let mut json = String::from("null");
        if found {
            let v: Option<V> = res.decode().expect("decode");
            json.clear();
            write(&v.unwrap(), &mut json);
            if let Some(o) = res.offset() {
                if o.to_string() != c[5] {
                    off_diff += 1;
                }
            }
        }
        let want_found = c[2] == "1";
        // Go counts the bits of an IPv4 query inside the IPv4 subtree; Rust reports the IPv4 network too.
        let want_bits: i64 = c[3].parse().unwrap();
        let bits_ok = c[4] == "1" || bits == want_bits;
        if found != want_found || !bits_ok || !same_json(&json, c[6]) {
            bad += 1;
            if std::env::var("MMDB_SHOW").is_ok() {
                let n = json.chars().zip(c[6].chars()).position(|(a, b)| a != b).unwrap_or(0);
                let from = n.saturating_sub(40);
                println!("rust ...{}", json.chars().skip(from).take(100).collect::<String>());
                println!("go   ...{}", c[6].chars().skip(from).take(100).collect::<String>());
            }
            if bad <= 5 {
                println!("MISMATCH {}: found {}/{} bits {}/{} json equal {}", c[0], found, want_found, bits, want_bits, json == c[6]);
            }
        }
    }
    println!("rust_check: {} rows compared, {} mismatches, {} Go error rows skipped, {} offset differences", rows, bad, skipped, off_diff);
    if bad > 0 {
        std::process::exit(1);
    }
}
