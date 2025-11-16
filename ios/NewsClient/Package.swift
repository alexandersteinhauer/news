// swift-tools-version: 6.2

import PackageDescription

let package = Package(
    name: "NewsClient",
    platforms: [.iOS(.v18)],
    products: [
        .library(
            name: "NewsClient",
            targets: ["NewsClient"]
        ),
    ],
    dependencies: [
        .package(url: "https://github.com/apple/swift-openapi-generator", exact: "1.10.3"),
        .package(url: "https://github.com/apple/swift-openapi-runtime", exact: "1.8.3"),
        .package(url: "https://github.com/apple/swift-openapi-urlsession", exact: "1.2.0"),
    ],
    targets: [
        .target(
            name: "NewsClient",
            dependencies: [
                .product(name: "OpenAPIRuntime", package: "swift-openapi-runtime"),
                .product(name: "OpenAPIURLSession", package: "swift-openapi-urlsession"),
            ],
            plugins: [
                .plugin(name: "OpenAPIGenerator", package: "swift-openapi-generator"),
            ]
        ),
    ]
)
