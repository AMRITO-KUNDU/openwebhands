import SiteHeader from "../components/SiteHeader";
import HeroSection from "../components/HeroSection";
import SignalStrip from "../components/SignalStrip";
import ProofSection from "../components/ProofSection";
import DeltaSection from "../components/DeltaSection";
import FlowSection from "../components/FlowSection";
import IntegrationsSection from "../components/IntegrationsSection";
import CapabilitiesSection from "../components/CapabilitiesSection";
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
        <ProofSection />
        <DeltaSection />
        <FlowSection />
        <IntegrationsSection />
        <CapabilitiesSection />
        <InstallSection />
        <FaqSection />
        <ClosingSection />
      </main>
      <SiteFooter />
    </>
  );
}
