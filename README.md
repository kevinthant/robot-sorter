# Robot Sorter Demo Project

## Introduction

This project is a demonstration application written in **Go (Golang)**. It simulates a robotic sorting system that classifies incoming packages and routes them into appropriate bins based on their **dimensions** and **weight**.

Each package is evaluated against configurable threshold values to determine whether it is considered **Bulky**, **Heavy**, or both.

---

## Package Classification Rules

A package may be classified as follows:

### Bulky

A package is classified as **Bulky** if **any** of the following conditions are met:

- Its **width, length, or height** exceeds the dimension threshold  
  - Default threshold: **150 cm**
- Its **volume** exceeds the volume threshold  
  - Default threshold: **1,000,000 cm³**

### Heavy

A package is classified as **Heavy** if:

- Its **mass** exceeds the weight threshold  
  - Default threshold: **20 kg**

---

## Sorting Logic

Based on the classification results, the robot assigns each package to one of three bins:

- **Standard** — The package is neither Bulky nor Heavy  
- **Special** — The package is either Bulky *or* Heavy  
- **Rejected** — The package is both Bulky *and* Heavy  

---

## Getting Started

### Prerequisites

- Go (Golang) installed on your system  
  - Download: https://go.dev/dl/

### Build the Project

```bash
go build .
