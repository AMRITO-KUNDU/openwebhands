import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { BrowserRouter, Routes, Route } from "react-router-dom";
import Layout from "./components/Layout.jsx";
import Home from "./pages/Home.jsx";
import Product from "./pages/Product.jsx";
import Solutions from "./pages/Solutions.jsx";
import Showcase from "./pages/Showcase.jsx";
import Resources from "./pages/Resources.jsx";
import Pricing from "./pages/Pricing.jsx";
import Company from "./pages/Company.jsx";
import Integrations from "./pages/Integrations.jsx";
import Comparisons from "./pages/Comparisons.jsx";
import License from "./pages/License.jsx";
import Contributing from "./pages/Contributing.jsx";
import Security from "./pages/Security.jsx";
import NotFound from "./pages/NotFound.jsx";
import "./index.css";

createRoot(document.getElementById("root")).render(
  <StrictMode>
    <BrowserRouter>
      <Routes>
        <Route element={<Layout />}>
          <Route index element={<Home />} />
          <Route path="product" element={<Product />} />
          <Route path="solutions" element={<Solutions />} />
          <Route path="showcase" element={<Showcase />} />
          <Route path="resources" element={<Resources />} />
          <Route path="pricing" element={<Pricing />} />
          <Route path="company" element={<Company />} />
          <Route path="integrations" element={<Integrations />} />
          <Route path="comparisons" element={<Comparisons />} />
          <Route path="license" element={<License />} />
          <Route path="contributing" element={<Contributing />} />
          <Route path="security" element={<Security />} />
          <Route path="*" element={<NotFound />} />
        </Route>
      </Routes>
    </BrowserRouter>
  </StrictMode>
);
