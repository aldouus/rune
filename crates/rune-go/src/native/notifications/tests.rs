use super::*;

#[test]
fn preserves_notification_actions_and_group() {
    let n = parse(r#"{"id":"m","title":"Message","body":"Hello","payload":"α","sound":true,"group":"inbox","expires":12,"actions":[{"id":"read","label":"Read"}]}"#).unwrap();
    let expected = Notification::new("m", "Message")
        .body("Hello")
        .info("payload", "α")
        .group("inbox")
        .action("read", "Read")
        .sound(true)
        .expires_after(Duration::from_secs(12));
    assert_eq!(n, expected);
    assert!(parse(r#"{"id":"missing-title"}"#).is_err());
    assert!(parse(r#"{"id":"n","title":"Hi","actions":[{}]}"#).is_err());
}
