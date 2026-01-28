# Product Inventory Management System (Frontend)

A modern, responsive, and feature-rich web application for managing product inventory. Built with **Next.js 14**, **Tailwind CSS**, and **TypeScript**.

## 🚀 Overview

This application serves as the client-side interface for the Product Inventory System. It allows users to:
-   Visualize inventory statistics (Total products, Low stock counts).
-   Manage products (Create, Read, Update, Delete).
-   Search and filter inventory.
-   Navigate between a high-level **Dashboard** and detailed **Inventory** view.

It is designed with a premium user experience in mind, featuring glassmorphism, sticky headers, smooth transitions, and a mobile-first responsive layout.

## 🛠️ Tech Stack

-   **Framework**: [Next.js 14](https://nextjs.org/) (App Router)
-   **Language**: [TypeScript](https://www.typescriptlang.org/)
-   **Styling**: [Tailwind CSS](https://tailwindcss.com/)
-   **Icons**: Native Emojis & SVG
-   **Data Fetching**: Native `fetch` with a custom Proxy API Route
-   **State Management**: React Hooks (`useState`, `useEffect`)

## ✨ Key Features

### 1. Dashboard & Analytics
-   **Stats Cards**: Real-time view of Total Products and Low Stock items.
-   **Visual Charts**: Pie chart visualization of stock distribution (In Stock vs. Low Stock).
-   **Responsive Layout**: Grid layout that adapts from mobile to desktop.

### 2. Inventory Management
-   **Data Table**:
    -   **Sticky Header**: Column headers stay visible while scrolling.
    -   **Sorting**: Sort by Price (Ascending/Descending).
    -   **Pagination**: Client-side pagination with custom page controls.
    -   **Status Badges**: Auto-calculated status (In Stock, Low Stock, Out of Stock).
-   **CRUD Operations**:
    -   **Add/Edit**: Modal-based forms for creating and updating products.
    -   **Delete**: robust deletion with error handling (auto-recovery on server errors).
-   **Search & Filter**:
    -   Real-time search by Product Name.
    -   Filter by Category.

### 3. Modern UI/UX
-   **Floating Header**: A glassmorphic, sticky navigation bar that stays accessible.
-   **Adaptive Design**:
    -   **Mobile**: Action buttons are always visible; Header stacks vertically.
    -   **Desktop**: Action buttons appear on hover to reduce clutter.
-   **Dark Mode**: Fully supported dark theme integration.

## 🏗️ Architecture

### Proxy API Pattern
To avoid CORS issues and securely manage backend communication, this app uses a Next.js **Route Handler** as a proxy:
-   **Frontend** calls `/api/proxy/*`
-   **Next.js Server** forwards request to actual Backend URL (defined in env).
-   **Response** is relayed back to the client.

This logic is located in `app/api/proxy/[...path]/route.ts`.

### Project Structure
```
product-inventory/
├── app/
│   ├── api/proxy/       # Backend Proxy Handler
│   ├── auth/            # Login Page
│   ├── products/        # Main Application Area
│   │   ├── components/  # Reusable UI Components (Header, Table, Charts)
│   │   ├── inventory/   # Inventory Page Route
│   │   └── page.tsx     # Dashboard Page Route
│   ├── page.tsx         # Root Redirect
│   └── layout.tsx       # Root Layout
├── components/ui/       # Shared Generic Components (Button, Input, etc.)
├── lib/                 # Utilities
│   ├── api.ts           # API Client Functions
│   ├── auth.ts          # Authentication Helpers
│   └── logger.ts        # Logging Utility
└── types/               # TypeScript Interfaces (Product, Category)
```

## 🚦 Getting Started

### Prerequisites
-   Node.js 18+ installed.
-   A running backend server (Go/Python/Node) to handle the actual data.

### Installation

1.  **Clone the repository:**
    ```bash
    git clone <repository-url>
    cd product-inventory
    ```

2.  **Install dependencies:**
    ```bash
    npm install
    ```

3.  **Configure Environment:**
    Create a `.env.local` file in the root directory:
    ```env
    # The URL of your backend API
    BACKEND_URL=http://localhost:8080
    ```

4.  **Run the Development Server:**
    ```bash
    npm run dev
    ```

5.  **Open the App:**
    Visit `http://localhost:3000` in your browser.

## 🤝 Contributing

1.  Fork the repository.
2.  Create a feature branch (`git checkout -b feature/amazing-feature`).
3.  Commit your changes.
4.  Push to the branch.
5.  Open a Pull Request.

## 📝 License

This project is licensed under the MIT License.
