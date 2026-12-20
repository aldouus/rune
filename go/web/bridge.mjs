// Keep exceptions on the JS side for both Go runtimes. Deliver callbacks
// after Rune has released its event queue borrow, including during unmount.
export function install(JsEmbedHost) {
  globalThis.runeMount = (canvas, options, receive) => {
    let active = true;
    try {
      const deliver = event => {
        queueMicrotask(() => {
          if (active) receive(event);
        });
      };
      const host = JsEmbedHost.mount_with_ready(
        canvas, options, deliver, () => deliver('{"type":"ready"}'),
      );
      return {
        dispatch(command) {
          try {
            host.dispatch(command);
          } catch (error) {
            return String(error);
          }
        },
        dispose() {
          active = false;
          host.free();
        },
      };
    } catch (error) {
      active = false;
      return String(error);
    }
  };
}
