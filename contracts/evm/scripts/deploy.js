const hre = require("hardhat");

async function main() {
  console.log("Deploying RWA System Smart Contracts...");

  // Get deployer account
  const [deployer] = await hre.ethers.getSigners();
  console.log("Deploying contracts with account:", deployer.address);

  // Deploy RWAToken
  console.log("\nDeploying RWAToken...");
  const RWAToken = await hre.ethers.getContractFactory("RWAToken");
  const rwaToken = await RWAToken.deploy(
    "Real Estate Token", // name
    "RET",              // symbol
    "real_estate",      // assetType
    "asset-001",        // assetID
    hre.ethers.parseEther("1000000"), // assetValuation (1M USD)
    deployer.address    // admin
  );
  await rwaToken.waitForDeployment();
  console.log("RWAToken deployed to:", await rwaToken.getAddress());

  // Deploy RWANFT
  console.log("\nDeploying RWANFT...");
  const RWANFT = await hre.ethers.getContractFactory("RWANFT");
  const rwaNFT = await RWANFT.deploy(deployer.address);
  await rwaNFT.waitForDeployment();
  console.log("RWANFT deployed to:", await rwaNFT.getAddress());

  // Mint some initial tokens for testing
  console.log("\nMinting initial tokens...");
  const mintAmount = hre.ethers.parseUnits("1000", 18);
  const mintTx = await rwaToken.mint(deployer.address, mintAmount);
  await mintTx.wait();
  console.log("Minted", hre.ethers.formatUnits(mintAmount, 18), "tokens to", deployer.address);

  // Mint an NFT for testing
  console.log("\nMinting test NFT...");
  const nftTx = await rwaNFT.safeMint(
    deployer.address,
    "ipfs://QmTest123456789",
    "real_estate",
    "property-001",
    hre.ethers.parseEther("500000"),
    "0x1234567890abcdef"
  );
  await nftTx.wait();
  console.log("Minted NFT to", deployer.address);

  console.log("\n✅ Deployment complete!");
  console.log("\nContract Addresses:");
  console.log("RWAToken:", await rwaToken.getAddress());
  console.log("RWANFT:", await rwaNFT.getAddress());
}

main()
  .then(() => process.exit(0))
  .catch((error) => {
    console.error(error);
    process.exit(1);
  });
