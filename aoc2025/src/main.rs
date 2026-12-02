mod day08;

fn main() {
    if let Err(e) = day08::run() {
        eprintln!("run() failed: {e}");
    }
}
