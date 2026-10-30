import SiteHeader from "../components/SiteHeader";
import HeroSection from "../components/HeroSection";
import SignalStrip from "../components/SignalStrip";
import FlowSection from "../components/FlowSection";
import DeltaSection from "../components/DeltaSection";
import CapabilitiesSection from "../components/CapabilitiesSection";
import IntegrationsSection from "../components/IntegrationsSection";
import ProofSection from "../components/ProofSection";
import InstallSection from "../components/InstallSection";
import FaqSection from "../components/FaqSection";
import ClosingSection from "../components/ClosingSection";
import SiteFooter from "../components/SiteFooter";

export default function HomePage() {
  return (
    <>
      <SiteHeader />
      <main id="top">
        <HeroSection />
        <SignalStrip />
        <FlowSection />
        <DeltaSection />
        <CapabilitiesSection />
        <IntegrationsSection />
        <InstallSection />
        <ProofSection />
        <FaqSection />
        <ClosingSection />
      </main>
      <SiteFooter />
    </>
  );
}
