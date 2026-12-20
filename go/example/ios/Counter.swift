import SwiftUI

@main
struct CounterApp: App {
    var body: some Scene {
        WindowGroup {
            RuneHostView(factory: { GoRuneView() })
                .ignoresSafeArea()
        }
    }
}
