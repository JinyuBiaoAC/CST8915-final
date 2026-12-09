use crate::model::Product;
use crate::configuration::Settings;

pub fn fetch_products(_settings: &Settings) -> Vec<Product> {
    vec![
        Product {
            id: 1,
            name: "NVIDIA GeForce RTX 5070 Ti".to_string(),
            price: 1200.0,
            description: "High-performance graphics card for gaming and content creation.".to_string(),
            image: "/gpu.jpg".to_string()
        },
        Product {
            id: 2,
            name: "Gaming Laptop".to_string(),
            price: 1500.0,
            description: "A powerful laptop designed for gaming, productivity, and multitasking.".to_string(),
            image: "/laptop.jpg".to_string()
        },
        Product {
            id: 3,
            name: "Gaming Monitor".to_string(),
            price: 400.0,
            description: "High-refresh-rate monitor for smooth and responsive gaming.".to_string(),
            image: "/monitor.jpg".to_string()
        },
        Product {
            id: 4,
            name: "Mechanical Keyboard".to_string(),
            price: 150.0,
            description: "Mechanical gaming keyboard with responsive switches and RGB lighting.".to_string(),
            image: "/keyboard.jpg".to_string()
        },
        Product {
            id: 5,
            name: "Wireless Gaming Mouse".to_string(),
            price: 80.0,
            description: "Lightweight wireless mouse designed for precision and fast response.".to_string(),
            image: "/mouse.jpg".to_string()
        },
        Product {
            id: 6,
            name: "Gaming Headset".to_string(),
            price: 130.0,
            description: "Comfortable gaming headset with immersive audio and a built-in microphone.".to_string(),
            image: "/headset.jpg".to_string()
        }
    ]
}
