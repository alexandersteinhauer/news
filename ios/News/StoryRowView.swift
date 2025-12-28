import SwiftUI
import NewsClient

struct StoryRowView: View {
    let story: NewsClient.Components.Schemas.Story
    
    private var linkHost: any StringProtocol {
        URL(string: story.url)?.host()?.trimmingPrefix("www.") ?? ""
    }
    
    var body: some View {
        HStack(spacing: 0) {
            VStack(alignment: .leading) {
                Text(story.title)
                    .lineLimit(2)
                
                Text(linkHost)
                    .font(.callout)
                    .foregroundStyle(.secondary)
                    .lineLimit(1)
            }
            Spacer()
        }
    }
}

#Preview(traits: .sizeThatFitsLayout) {
    StoryRowView(story: .init(id: "", title: "Story Title", url: "https://example.org"))
}
